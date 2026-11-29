package runner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"compres-foto/internal/converter"
)

// Config mengatur eksekusi batch atau single-file.
type Config struct {
	InputPath  string
	OutputPath string
	Recursive  bool
	Workers    int
	Options    converter.Options
}

type job struct {
	inputPath  string
	outputPath string
	opts       converter.Options
}

type jobOutput struct {
	res converter.Result
	err error
}

// Summary merangkum hasil keseluruhan proses.
type Summary struct {
	TotalFiles int
	Succeeded  int
	Skipped    int
	Failed     int
	TotalOrig  int64
	TotalNew   int64
	Elapsed    time.Duration
}

// Run mengeksekusi proses kompresi/konversi untuk 1 file atau seluruh folder.
func Run(cfg Config) (Summary, error) {
	start := time.Now()
	summary := Summary{}

	info, err := os.Stat(cfg.InputPath)
	if err != nil {
		return summary, fmt.Errorf("input tidak ditemukan: %w", err)
	}

	var jobs []job
	if !info.IsDir() {
		j, err := buildSingleFileJob(cfg)
		if err != nil {
			return summary, err
		}
		jobs = []job{j}
	} else {
		jobs, err = buildDirectoryJobs(cfg)
		if err != nil {
			return summary, err
		}
	}

	summary.TotalFiles = len(jobs)
	if len(jobs) == 0 {
		fmt.Println("Tidak ada file gambar yang didukung ditemukan.")
		summary.Elapsed = time.Since(start)
		return summary, nil
	}

	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}
	if workers > len(jobs) {
		workers = len(jobs)
	}

	jobCh := make(chan job, len(jobs))
	resCh := make(chan jobOutput, len(jobs))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				r, err := converter.ProcessFile(j.inputPath, j.outputPath, j.opts)
				resCh <- jobOutput{res: r, err: err}
			}
		}()
	}

	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	go func() {
		wg.Wait()
		close(resCh)
	}()

	idx := 0
	for out := range resCh {
		idx++
		prefix := fmt.Sprintf("[%d/%d]", idx, len(jobs))
		if out.err != nil {
			summary.Failed++
			fmt.Printf("%s GAGAL  %s -> %v\n", prefix, out.res.InputPath, out.err)
			continue
		}
		if out.res.Skipped {
			summary.Skipped++
			fmt.Printf("%s SKIP   %s (%s)\n", prefix, out.res.InputPath, out.res.SkipReason)
			continue
		}

		summary.Succeeded++
		summary.TotalOrig += out.res.OrigSize
		summary.TotalNew += out.res.NewSize

		diffPct := calcSavedPercent(out.res.OrigSize, out.res.NewSize)
		note := ""
		if out.res.KeptOriginal {
			note = " [asli dipertahankan]"
		} else if out.res.OrigWidth != out.res.NewWidth || out.res.OrigHeight != out.res.NewHeight {
			note = fmt.Sprintf(" [%dx%d -> %dx%d]", out.res.OrigWidth, out.res.OrigHeight, out.res.NewWidth, out.res.NewHeight)
		}

		fmt.Printf("%s OK     %s -> %s | %s -> %s (%s)%s\n",
			prefix,
			filepath.Base(out.res.InputPath),
			filepath.Base(out.res.OutputPath),
			FormatBytes(out.res.OrigSize),
			FormatBytes(out.res.NewSize),
			diffPct,
			note,
		)
	}

	summary.Elapsed = time.Since(start)
	return summary, nil
}

func buildSingleFileJob(cfg Config) (job, error) {
	opts := cfg.Options
	inFormat, _ := converter.DetectFormatFromExt(cfg.InputPath)
	outPath := cfg.OutputPath

	// Jika -f tidak ditentukan secara eksplisit tetapi -o memiliki ekstensi format gambar valid,
	// otomatis infer format target dari ekstensi -o (misal: -o hasil.avif).
	if outPath != "" && !isDirPath(outPath) && (opts.TargetFormat == converter.FormatSame || opts.TargetFormat == "") {
		if ext := filepath.Ext(outPath); ext != "" {
			if parsed, err := converter.ParseOutputFormat(ext); err == nil && converter.SupportedOutputFormats[parsed] {
				opts.TargetFormat = parsed
			}
		}
	}

	targetFmt := resolveTargetFormat(inFormat, opts.TargetFormat)

	if outPath == "" {
		dir := filepath.Dir(cfg.InputPath)
		base := strings.TrimSuffix(filepath.Base(cfg.InputPath), filepath.Ext(cfg.InputPath))
		if targetFmt == inFormat {
			outPath = filepath.Join(dir, base+"_compressed"+targetFmt.Extension())
		} else {
			outPath = filepath.Join(dir, base+targetFmt.Extension())
		}
	} else if isDirPath(outPath) {
		base := strings.TrimSuffix(filepath.Base(cfg.InputPath), filepath.Ext(cfg.InputPath))
		outPath = filepath.Join(outPath, base+targetFmt.Extension())
	}

	return job{
		inputPath:  cfg.InputPath,
		outputPath: outPath,
		opts:       opts,
	}, nil
}

func buildDirectoryJobs(cfg Config) ([]job, error) {
	inDir := filepath.Clean(cfg.InputPath)
	outDir := cfg.OutputPath
	if outDir == "" {
		outDir = inDir + "_output"
	} else {
		outDir = filepath.Clean(outDir)
	}

	var jobs []job
	walkFn := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Jangan masuk ke folder output jika berada di dalam folder input
			if path != inDir && filepath.Clean(path) == outDir {
				return filepath.SkipDir
			}
			if path != inDir && !cfg.Recursive {
				return filepath.SkipDir
			}
			return nil
		}

		if !converter.IsSupportedInput(path) {
			return nil
		}

		rel, err := filepath.Rel(inDir, path)
		if err != nil {
			return err
		}

		inFormat, _ := converter.DetectFormatFromExt(path)
		targetFmt := resolveTargetFormat(inFormat, cfg.Options.TargetFormat)

		relNoExt := strings.TrimSuffix(rel, filepath.Ext(rel))
		outPath := filepath.Join(outDir, relNoExt+targetFmt.Extension())

		jobs = append(jobs, job{
			inputPath:  path,
			outputPath: outPath,
			opts:       cfg.Options,
		})
		return nil
	}

	if err := filepath.WalkDir(inDir, walkFn); err != nil {
		return nil, fmt.Errorf("gagal memindai folder input: %w", err)
	}

	return jobs, nil
}

func resolveTargetFormat(inFormat, target converter.Format) converter.Format {
	if target != "" && target != converter.FormatSame {
		return target
	}
	if inFormat == converter.FormatHEIC || inFormat == "" {
		return converter.FormatJPEG
	}
	return inFormat
}

func isDirPath(p string) bool {
	if strings.HasSuffix(p, string(os.PathSeparator)) || strings.HasSuffix(p, "/") {
		return true
	}
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// FormatBytes mengubah byte menjadi string yang mudah dibaca (KB, MB, GB).
func FormatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func calcSavedPercent(orig, now int64) string {
	if orig <= 0 {
		return "0.0%"
	}
	diff := float64(now-orig) / float64(orig) * 100.0
	if diff <= 0 {
		return fmt.Sprintf("%.1f%%", diff)
	}
	return fmt.Sprintf("+%.1f%%", diff)
}

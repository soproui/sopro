package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/tabwriter"
)

type fileSize struct {
	Path   string `json:"path"`
	Raw    int    `json:"raw"`
	Gzip   int    `json:"gzip"`
	Brotli int    `json:"brotli"` // -1 when the brotli tool is unavailable
}

type sizeReport struct {
	Files []fileSize `json:"files"`
	Total fileSize   `json:"total"`
}

func cmdSize(args []string) error {
	fl := flag.NewFlagSet("size", flag.ExitOnError)
	asJSON := fl.Bool("json", false, "print JSON")
	budget := fl.Float64("budget-kb", 0, "fail when the compressed total exceeds this many KB (1 KB = 1000 bytes)")
	fl.Parse(args)
	dir := "dist"
	if fl.NArg() > 0 {
		dir = fl.Arg(0)
	}

	brotli, _ := exec.LookPath("brotli")
	rep := sizeReport{Total: fileSize{Path: "total"}}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(p, ".gz") || strings.HasSuffix(p, ".br") {
			return err // precompressed copies are not extra downloads
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		f := fileSize{Path: filepath.ToSlash(rel), Raw: len(data), Brotli: -1}
		var buf bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		zw.Write(data)
		zw.Close()
		f.Gzip = buf.Len()
		if brotli != "" {
			out, err := exec.Command(brotli, "-q", "11", "-c", p).Output()
			if err != nil {
				return fmt.Errorf("brotli %s: %w", p, err)
			}
			f.Brotli = len(out)
		}
		rep.Files = append(rep.Files, f)
		rep.Total.Raw += f.Raw
		rep.Total.Gzip += f.Gzip
		rep.Total.Brotli += f.Brotli
		return nil
	})
	if err != nil {
		return err
	}
	if len(rep.Files) == 0 {
		return fmt.Errorf("no files in %s", dir)
	}
	if brotli == "" {
		rep.Total.Brotli = -1
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return err
		}
	} else {
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
		fmt.Fprintln(tw, "file\traw\tgzip -9\tbrotli -q 11\t")
		for _, f := range append(rep.Files, rep.Total) {
			br := "n/a"
			if f.Brotli >= 0 {
				br = fmt.Sprint(f.Brotli)
			}
			fmt.Fprintf(tw, "%s\t%d\t%d\t%s\t\n", f.Path, f.Raw, f.Gzip, br)
		}
		tw.Flush()
	}

	if *budget > 0 {
		compressed, kind := rep.Total.Brotli, "brotli"
		if compressed < 0 {
			compressed, kind = rep.Total.Gzip, "gzip"
		}
		if float64(compressed) > *budget*1000 {
			return fmt.Errorf("size budget exceeded: %d bytes (%s) > %.0f KB", compressed, kind, *budget)
		}
	}
	return nil
}

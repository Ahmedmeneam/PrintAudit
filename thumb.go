package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

const thumbPx = 128

// downscale shrinks img to fit max x max, averaging a few samples per output pixel, on a white background.
func downscale(src image.Image, max int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	k := float64(max) / float64(w)
	if hk := float64(max) / float64(h); hk < k {
		k = hk
	}
	if k > 1 {
		k = 1
	}
	dw, dh := int(float64(w)*k+.5), int(float64(h)*k+.5)
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	out := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			x0, x1 := b.Min.X+x*w/dw, b.Min.X+(x+1)*w/dw
			y0, y1 := b.Min.Y+y*h/dh, b.Min.Y+(y+1)*h/dh
			sx, sy := max2(1, (x1-x0)/4), max2(1, (y1-y0)/4)
			var r, g, bl, n uint32
			for yy := y0; yy < y1 || yy == y0; yy += sy {
				for xx := x0; xx < x1 || xx == x0; xx += sx {
					cr, cg, cb, ca := src.At(xx, yy).RGBA()
					r, g, bl, n = r+cr+(0xffff-ca), g+cg+(0xffff-ca), bl+cb+(0xffff-ca), n+1 // premultiplied, over white
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r / n >> 8), uint8(g / n >> 8), uint8(bl / n >> 8), 255})
		}
	}
	return out
}
func max2(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// psdPreview returns the small JPEG Photoshop stores near the start of a PSD/PSB (image resource 1036).
func psdPreview(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	head := make([]byte, 30)
	if _, err = io.ReadFull(f, head); err != nil || string(head[:4]) != "8BPS" {
		return nil
	}
	if _, err = f.Seek(int64(binary.BigEndian.Uint32(head[26:])), io.SeekCurrent); err != nil {
		return nil
	}
	if _, err = io.ReadFull(f, head[:4]); err != nil {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(min(binary.BigEndian.Uint32(head), 32<<20))))
	if err != nil {
		return nil
	}
	for len(b) > 12 && string(b[:4]) == "8BIM" {
		id, off := binary.BigEndian.Uint16(b[4:]), 6+(int(b[6])+2)&^1
		if off+4 > len(b) {
			return nil
		}
		size := int(binary.BigEndian.Uint32(b[off:]))
		off += 4
		if size < 0 || size > len(b)-off {
			return nil
		}
		if id == 1036 && size > 28 {
			return b[off+28 : off+size]
		}
		b = b[min(len(b), off+(size+1)&^1):]
	}
	return nil
}

// cdrPreview returns the preview picture CorelDRAW keeps inside newer CDR files (they are ZIP archives).
func cdrPreview(path string) []byte {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer z.Close()
	for _, e := range z.File {
		n := strings.ToLower(e.Name)
		if strings.HasSuffix(n, "thumbnail.png") || strings.HasSuffix(n, "page1.png") {
			r, err := e.Open()
			if err != nil {
				return nil
			}
			defer r.Close()
			b, _ := io.ReadAll(io.LimitReader(r, 5<<20))
			return b
		}
	}
	return nil
}

// headerOnly types have a ready-made preview inside, so their size does not matter.
func headerOnly(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".psd", ".psb", ".cdr":
		return true
	}
	return false
}

// nativeThumb handles PNG, JPEG, GIF, PSD and CDR without any Windows help.
func nativeThumb(path string) ([]byte, bool) {
	var f io.ReadSeeker
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		file, err := os.Open(path)
		if err != nil {
			return nil, false
		}
		defer file.Close()
		f = file
	case ".psd", ".psb":
		f = bytes.NewReader(psdPreview(path))
	case ".cdr":
		f = bytes.NewReader(cdrPreview(path))
	default:
		return nil, false
	}
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width*cfg.Height > 60_000_000 { // refuse decompression bombs
		return nil, false
	}
	f.Seek(0, 0)
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, false
	}
	var buf bytes.Buffer
	if jpeg.Encode(&buf, downscale(img, thumbPx), &jpeg.Options{Quality: 70}) != nil {
		return nil, false
	}
	return buf.Bytes(), true
}

var _ = png.Decode
var _ = gif.Decode

type thumbJob struct {
	path, fid string
	force     bool
}
type thumbs struct {
	dir   string
	jobs  chan thumbJob // files that just changed
	slow  chan thumbJob // files that were already there
	on    atomic.Bool
	maxMB atomic.Int64
}

func startThumbs(agentDir string) *thumbs {
	t := &thumbs{dir: filepath.Join(agentDir, "thumbs"), jobs: make(chan thumbJob, 20000), slow: make(chan thumbJob, 100)}
	os.MkdirAll(t.dir, 0700)
	t.on.Store(true)
	t.maxMB.Store(200)
	go t.run()
	return t
}
func (t *thumbs) file(fid string) string { return filepath.Join(t.dir, fid+".jpg") }
func (t *thumbs) add(path, fid string, force bool) {
	if fid == "" || !t.on.Load() {
		return
	}
	select {
	case t.jobs <- thumbJob{path, fid, force}:
	default: // queue full: skip, never block the monitor
	}
}
func (t *thumbs) addSlow(j thumbJob) {
	if t.on.Load() {
		t.slow <- j // waits, so nothing is dropped
	}
}

// ready says whether an event can be sent: its picture exists, or it has waited long enough.
func (t *thumbs) ready(e Event, now int64) bool {
	if !t.on.Load() || e.TF == "" || e.Kind == "delete" || now-e.Time > 12 {
		return true
	}
	st, err := os.Stat(t.file(e.TF))
	return err == nil && (e.Kind == "rename" || e.Kind == "move" || st.ModTime().Unix() >= e.Time)
}
func skipName(p string) bool {
	n := strings.ToLower(filepath.Base(p))
	return strings.HasPrefix(n, "~") || strings.HasSuffix(n, ".tmp") || strings.HasSuffix(n, ".part") || strings.HasSuffix(n, ".crdownload")
}

// run makes previews one at a time, spending at most about a third of the time working.
func (t *thumbs) run() {
	var batch []thumbJob
	timer := time.NewTimer(time.Hour)
	flush := func() {
		if len(batch) > 0 {
			t0 := time.Now()
			shellThumbs(batch, t)
			time.Sleep(2 * time.Since(t0))
			batch = nil
		}
	}
	for {
		var j thumbJob
		got := false
		select { // changed files go first
		case j = <-t.jobs:
			got = true
		default:
			select {
			case j = <-t.jobs:
				got = true
			case j = <-t.slow:
				got = true
			case <-timer.C:
				flush()
			}
		}
		if got {
			if !t.on.Load() || skipName(j.path) {
				continue
			}
			if !j.force {
				if _, err := os.Stat(t.file(j.fid)); err == nil {
					continue
				}
			}
			st, err := os.Stat(j.path)
			if err != nil || st.IsDir() || st.Size() > t.maxMB.Load()<<20 && !headerOnly(j.path) {
				continue
			}
			t0 := time.Now()
			if b, ok := nativeThumb(j.path); ok {
				os.WriteFile(t.file(j.fid), b, 0600)
				time.Sleep(time.Duration(max2(30, int(2*time.Since(t0)/time.Millisecond))) * time.Millisecond)
				continue
			}
			batch = append(batch, j)
			if len(batch) == 1 {
				timer.Reset(2 * time.Second)
			}
			if len(batch) >= 25 {
				flush()
			}
		}
	}
}

// shellThumbs asks Windows for previews of any file type it can preview (PDF, Office, PSD, video, ...),
// falling back to the file-type icon. Failures are silent: the dashboard then shows a file-type tile.
func shellThumbs(batch []thumbJob, t *thumbs) {
	type item struct{ S, D string }
	var items []item
	for _, j := range batch {
		items = append(items, item{j.path, t.file(j.fid)})
	}
	list := filepath.Join(t.dir, "batch.json")
	b, _ := json.Marshal(items)
	if os.WriteFile(list, b, 0600) != nil {
		return
	}
	defer os.Remove(list)
	ps(shellScript, "PA_LIST="+list)
}

const shellScript = "Add-Type -ReferencedAssemblies System.Drawing -TypeDefinition @'\n" + `using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.Runtime.InteropServices;
public static class PaThumb {
  [StructLayout(LayoutKind.Sequential)] public struct SIZE { public int cx; public int cy; }
  [ComImport, Guid("bcc18b79-ba16-442f-80c4-8a59c30c463b"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  public interface IShellItemImageFactory { [PreserveSig] int GetImage(SIZE size, int flags, out IntPtr phbm); }
  [DllImport("shell32.dll", CharSet = CharSet.Unicode, PreserveSig = false)]
  static extern void SHCreateItemFromParsingName(string path, IntPtr pbc, ref Guid riid, out IShellItemImageFactory ppv);
  [DllImport("gdi32.dll")] static extern bool DeleteObject(IntPtr h);
  public static bool Save(string src, string dst, int px) {
    Guid g = new Guid("bcc18b79-ba16-442f-80c4-8a59c30c463b");
    IShellItemImageFactory f; SHCreateItemFromParsingName(src, IntPtr.Zero, ref g, out f);
    SIZE s; s.cx = px; s.cy = px; IntPtr h;
    if (f.GetImage(s, 0, out h) != 0) return false;
    try {
      using (Bitmap raw = Image.FromHbitmap(h))
      using (Bitmap bmp = new Bitmap(raw.Width, raw.Height, PixelFormat.Format24bppRgb)) {
        using (Graphics gr = Graphics.FromImage(bmp)) { gr.Clear(Color.White); gr.DrawImage(raw, 0, 0, raw.Width, raw.Height); }
        bmp.Save(dst, ImageFormat.Jpeg);
      }
      return true;
    } finally { DeleteObject(h); }
  }
}
` + "'@\n" + `$items = @(Get-Content -Raw -LiteralPath $env:PA_LIST -Encoding UTF8 | ConvertFrom-Json)
foreach ($i in $items) { try { [PaThumb]::Save($i.S, $i.D, 128) | Out-Null } catch {} }`

// prune removes previews of files that no longer exist (and are not waiting to be sent) and keeps the folder under ~400 MB.
func (t *thumbs) prune(live map[string]bool, queue []Event) {
	keep := map[string]bool{}
	for _, e := range queue {
		if e.TF != "" {
			keep[e.TF] = true
		}
	}
	ents, _ := os.ReadDir(t.dir)
	type fi struct {
		p    string
		mod  time.Time
		size int64
	}
	var all []fi
	var total int64
	for _, e := range ents {
		id := strings.TrimSuffix(e.Name(), ".jpg")
		if e.IsDir() || id == e.Name() {
			continue
		}
		p := filepath.Join(t.dir, e.Name())
		if !live[id] && !keep[id] {
			os.Remove(p)
			continue
		}
		if i, err := e.Info(); err == nil {
			all = append(all, fi{p, i.ModTime(), i.Size()})
			total += i.Size()
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].mod.Before(all[j].mod) })
	for _, f := range all {
		if total < 400<<20 {
			break
		}
		os.Remove(f.p)
		total -= f.size
	}
}

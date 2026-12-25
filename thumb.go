package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const thumbPx = 128
const maxThumbBytes = 8 * 1024

func validJPEG(b []byte) bool {
	if len(b) == 0 || len(b) > 150000 {
		return false
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width <= 0 || c.Height <= 0 || c.Width > 256 || c.Height > 256 {
		return false
	}
	_, err = jpeg.Decode(bytes.NewReader(b))
	return err == nil
}
func smallJPEG(img image.Image) ([]byte, bool) {
	for _, px := range []int{thumbPx, 96, 64} {
		scaled := downscale(img, px)
		for _, q := range []int{75, 60, 45, 30} {
			var b bytes.Buffer
			if jpeg.Encode(&b, scaled, &jpeg.Options{Quality: q}) == nil && b.Len() <= maxThumbBytes {
				return b.Bytes(), true
			}
		}
	}
	return nil, false
}
func currentPreviewKey(p string) string {
	st, err := os.Stat(p)
	if err != nil || st.IsDir() {
		return ""
	}
	return previewKey(p, Meta{Size: st.Size(), Mod: st.ModTime().UnixNano(), ID: fileID(p)})
}
func (t *thumbs) storePreview(j thumbJob, b []byte) bool {
	if currentPreviewKey(j.path) != j.fid || len(b) > maxThumbBytes || !validJPEG(b) {
		return false
	}
	return writePreviewAtomicChecked(t.file(j.fid), b, func() bool { return currentPreviewKey(j.path) == j.fid }) == nil
}

// Sync the small image before acknowledging the upload. An incomplete image
// must never be visible as a completed cache entry.
func writePreviewAtomic(p string, b []byte) error {
	return writePreviewAtomicChecked(p, b, func() bool { return true })
}
func writePreviewAtomicChecked(p string, b []byte, check func() bool) error {
	tmp, err := os.CreateTemp(filepath.Dir(p), "preview-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Sync()
	}
	ce := tmp.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		return err
	}
	if !check() {
		return fmt.Errorf("file version changed")
	}
	return os.Rename(tmp.Name(), p)
}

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
	f, err := openShared(path)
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
		file, err := openShared(path)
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
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 24_000_000 { // refuse decompression bombs
		return nil, false
	}
	f.Seek(0, 0)
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, false
	}
	return smallJPEG(img)
}

var _ = png.Decode
var _ = gif.Decode

type thumbJob struct {
	path, fid string
	force     bool
}
type thumbs struct {
	dir     string
	jobs    chan thumbJob
	slow    chan thumbJob
	shell   chan thumbJob
	on      atomic.Bool
	maxMB   atomic.Int64
	mu      sync.Mutex
	active  map[string]bool
	retry   map[string]time.Time
	workers int
}

func newThumbs(agentDir string, workers int) *thumbs {
	t := &thumbs{dir: filepath.Join(agentDir, "thumbs"), jobs: make(chan thumbJob, 2048), slow: make(chan thumbJob, 100), shell: make(chan thumbJob, 2048), active: map[string]bool{}, retry: map[string]time.Time{}, workers: workers}
	os.MkdirAll(t.dir, 0700)
	t.on.Store(true)
	t.maxMB.Store(1024)
	return t
}
func startThumbs(agentDir string) *thumbs {
	// Reserve CPU for the watcher, upload and print RIP. Never scale unboundedly.
	t := newThumbs(agentDir, max(1, min(4, runtime.NumCPU()/2)))
	for i := 0; i < t.workers; i++ {
		go t.run()
	}
	// Windows renders PDF and TIFF. Two lanes keep up with a busy folder
	// without competing hard with the print software.
	for i := 0; i < 2; i++ {
		go t.runShell()
	}
	return t
}
func (t *thumbs) file(fid string) string { return filepath.Join(t.dir, fid+".jpg") }
func (t *thumbs) enqueue(j thumbJob, slow bool) bool {
	if j.fid == "" || !t.on.Load() || !retryPreviewType(j.path) {
		return true
	}
	if !j.force {
		if st, err := os.Stat(t.file(j.fid)); err == nil && st.Size() > 0 && st.Size() <= maxThumbBytes {
			return true
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active[j.fid] || time.Now().Before(t.retry[j.fid]) {
		return true
	}
	ch := t.jobs
	if slow {
		ch = t.slow
	}
	select {
	case ch <- j:
		t.active[j.fid] = true
		return true
	default:
		return false
	}
}

// Changed-file jobs are also stored in the durable event/preview spool. A full
// in-memory channel is not a permanent loss: the spool reoffers them later.
func (t *thumbs) add(path, fid string, force bool) { t.enqueue(thumbJob{path, fid, force}, false) }
func (t *thumbs) addSlow(j thumbJob) {
	for t.on.Load() && !t.enqueue(j, true) {
		time.Sleep(250 * time.Millisecond)
	}
}
func (t *thumbs) finish(j thumbJob, retry bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.active, j.fid)
	if retry {
		t.retry[j.fid] = time.Now().Add(10 * time.Second)
	} else {
		delete(t.retry, j.fid)
	}
	if len(t.retry) > 8192 {
		now := time.Now()
		for k, v := range t.retry {
			if now.After(v) {
				delete(t.retry, k)
			}
		}
		if len(t.retry) > 16384 {
			t.retry = map[string]time.Time{}
		}
	}
}
func (t *thumbs) eligible(j thumbJob) bool {
	if !t.on.Load() || skipName(j.path) || currentPreviewKey(j.path) != j.fid {
		return false
	}
	if !j.force {
		if st, e := os.Stat(t.file(j.fid)); e == nil && st.Size() > 0 && st.Size() <= maxThumbBytes {
			return false
		}
	}
	st, err := os.Stat(j.path)
	return err == nil && !st.IsDir() && (st.Size() <= t.maxMB.Load()<<20 || headerOnly(j.path))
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

// Native decoding is independent of the bounded, single Windows rendering lane.
// Native jobs use at most 24 MP per decoder; larger images go to Windows.
func (t *thumbs) run() {
	for {
		var j thumbJob
		slow := false
		select {
		case j = <-t.jobs:
		default:
			select {
			case j = <-t.jobs:
			case j = <-t.slow:
				slow = true
			}
		}
		if !t.eligible(j) {
			t.finish(j, false)
			continue
		}
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		if ms.HeapAlloc > 384<<20 {
			time.Sleep(150 * time.Millisecond)
		}
		if b, ok := nativeThumb(j.path); ok {
			t.finish(j, !t.storePreview(j, b))
			if slow {
				time.Sleep(50 * time.Millisecond)
			}
			continue
		}
		// Do not block native workers on a slow PDF or TIFF decoder. Durable jobs retry.
		select {
		case t.shell <- j:
		default:
			t.finish(j, true)
		}
	}
}
func (t *thumbs) runShell() {
	for {
		first := <-t.shell
		batch := []thumbJob{first}
		timer := time.NewTimer(250 * time.Millisecond)
	collect:
		for len(batch) < 64 { // one PowerShell start is shared by the whole batch
			select {
			case j := <-t.shell:
				batch = append(batch, j)
			case <-timer.C:
				break collect
			}
		}
		timer.Stop()
		good := batch[:0]
		for _, j := range batch {
			if t.eligible(j) {
				good = append(good, j)
			} else {
				t.finish(j, false)
			}
		}
		if len(good) > 0 {
			shellThumbs(good, t)
		}
		for _, j := range good {
			_, e := os.Stat(t.file(j.fid))
			t.finish(j, e != nil)
		}
	}
}

// shellThumbs asks Windows for previews of any file type it can preview (PDF, Office, PSD, video, ...),
// falling back to the file-type icon. Failures are silent: the dashboard then shows a file-type tile.
func shellThumbs(batch []thumbJob, t *thumbs) {
	type item struct{ S, D string }
	var items []item
	for _, j := range batch {
		items = append(items, item{j.path, t.file(j.fid) + ".render"})
	}
	list := filepath.Join(t.dir, "batch-"+token(6)+".json")
	b, _ := json.Marshal(items)
	if os.WriteFile(list, b, 0600) != nil {
		return
	}
	defer os.Remove(list)
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", shellScript)
	hide(cmd)
	cmd.Env = append(os.Environ(), "PA_LIST="+list)
	if err := cmd.Run(); err != nil && runtime.GOOS == "windows" {
		liveLog(filepath.Dir(t.dir), fmt.Sprintf("preview renderer: %v", err))
	}
	for _, j := range batch {
		p := t.file(j.fid) + ".render"
		b, err := os.ReadFile(p)
		os.Remove(p)
		if err != nil {
			continue
		}
		if !validJPEG(b) {
			continue
		}
		img, err := jpeg.Decode(bytes.NewReader(b))
		if err == nil {
			if b, ok := smallJPEG(img); ok {
				t.storePreview(j, b)
			}
		}
	}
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
    if (f.GetImage(s, 8, out h) != 0) { Marshal.ReleaseComObject(f); return false; }
    try {
      using (Bitmap raw = Image.FromHbitmap(h))
      using (Bitmap bmp = new Bitmap(raw.Width, raw.Height, PixelFormat.Format24bppRgb)) {
        using (Graphics gr = Graphics.FromImage(bmp)) { gr.Clear(Color.White); gr.DrawImage(raw, 0, 0, raw.Width, raw.Height); }
        bmp.Save(dst, ImageFormat.Jpeg);
      }
      return true;
    } finally { DeleteObject(h); Marshal.ReleaseComObject(f); }
  }
}
` + "'@\n" + `$items = @(Get-Content -Raw -LiteralPath $env:PA_LIST -Encoding UTF8 | ConvertFrom-Json)
Add-Type -AssemblyName System.Drawing
function SaveSmall($img,$dst) {
 $scale=[Math]::Min(1.0,[Math]::Min(128.0/$img.Width,128.0/$img.Height))
 $w=[Math]::Max(1,[int]($img.Width*$scale));$h=[Math]::Max(1,[int]($img.Height*$scale))
 $b=[System.Drawing.Bitmap]::new($w,$h,[System.Drawing.Imaging.PixelFormat]::Format24bppRgb)
 try { $g=[System.Drawing.Graphics]::FromImage($b);try {$g.Clear([System.Drawing.Color]::White);$g.InterpolationMode=[System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic;$g.DrawImage($img,0,0,$w,$h)} finally {$g.Dispose()};$b.Save($dst,[System.Drawing.Imaging.ImageFormat]::Jpeg)}finally{$b.Dispose()}
}
function SaveWIC($src,$dst) {
 Add-Type -AssemblyName PresentationCore
 $stream=[IO.File]::Open($src,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]7)
 try {
  $im=[System.Windows.Media.Imaging.BitmapImage]::new();$im.BeginInit();$im.CacheOption=[System.Windows.Media.Imaging.BitmapCacheOption]::OnLoad;$im.StreamSource=$stream;$meta=[System.Windows.Media.Imaging.BitmapDecoder]::Create($stream,[System.Windows.Media.Imaging.BitmapCreateOptions]::DelayCreation,[System.Windows.Media.Imaging.BitmapCacheOption]::None);$frame=$meta.Frames[0];if($frame.PixelWidth -ge $frame.PixelHeight){$im.DecodePixelWidth=128}else{$im.DecodePixelHeight=128};$stream.Position=0;$im.EndInit()
  $enc=[System.Windows.Media.Imaging.PngBitmapEncoder]::new();$enc.Frames.Add([System.Windows.Media.Imaging.BitmapFrame]::Create($im));$mem=[IO.MemoryStream]::new()
  try {$enc.Save($mem);$mem.Position=0;$pic=[System.Drawing.Image]::FromStream($mem);try{SaveSmall $pic $dst}finally{$pic.Dispose()}}finally{$mem.Dispose()}
 }finally{$stream.Dispose()}
}
function SavePDF($src,$dst) {
 Add-Type -AssemblyName System.Runtime.WindowsRuntime
 $null=[Windows.Storage.StorageFile,Windows.Storage,ContentType=WindowsRuntime]
 $null=[Windows.Data.Pdf.PdfDocument,Windows.Data.Pdf,ContentType=WindowsRuntime]
 $null=[Windows.Storage.Streams.InMemoryRandomAccessStream,Windows.Storage.Streams,ContentType=WindowsRuntime]
 $null=[Windows.Data.Pdf.PdfPageRenderOptions,Windows.Data.Pdf,ContentType=WindowsRuntime]
 $m=[System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {$_.Name -eq 'AsTask' -and $_.IsGenericMethod -and $_.GetGenericArguments().Count -eq 1 -and $_.GetParameters().Count -eq 1} | Select-Object -First 1
 $a=[System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {$_.Name -eq 'AsTask' -and !$_.IsGenericMethod -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction'} | Select-Object -First 1
 $f=$m.MakeGenericMethod([Windows.Storage.StorageFile]).Invoke($null,@([Windows.Storage.StorageFile]::GetFileFromPathAsync($src)));$f.Wait();$d=$m.MakeGenericMethod([Windows.Data.Pdf.PdfDocument]).Invoke($null,@([Windows.Data.Pdf.PdfDocument]::LoadFromFileAsync($f.Result)));$d.Wait()
 if($d.Result.PageCount -lt 1){return}
 $page=$d.Result.GetPage(0);$mem=[Windows.Storage.Streams.InMemoryRandomAccessStream]::new()
 try { $opts=[Windows.Data.Pdf.PdfPageRenderOptions]::new();$size=$page.Size;$scale=[Math]::Min(128.0/$size.Width,128.0/$size.Height);$opts.DestinationWidth=[uint32][Math]::Max(1,[Math]::Round($size.Width*$scale));$opts.DestinationHeight=[uint32][Math]::Max(1,[Math]::Round($size.Height*$scale));$task=$a.Invoke($null,@($page.RenderToStreamAsync($mem,$opts)));$task.Wait();$mem.Seek(0);$net=[System.IO.WindowsRuntimeStreamExtensions]::AsStreamForRead($mem.GetInputStreamAt(0));try{$im=[System.Drawing.Image]::FromStream($net);try{SaveSmall $im $dst}finally{$im.Dispose()}}finally{$net.Dispose()} }finally{$mem.Dispose();$page.Dispose()}
}
foreach ($i in $items) {
 $ext=[IO.Path]::GetExtension($i.S).ToLowerInvariant()
 try {if($ext -eq '.pdf'){SavePDF $i.S $i.D} elseif($ext -in '.tif','.tiff','.jpg','.jpeg','.png'){ try{SaveWIC $i.S $i.D}catch{};if(!(Test-Path -LiteralPath $i.D)){ $im=[System.Drawing.Image]::FromFile($i.S);try{SaveSmall $im $i.D}finally{$im.Dispose()} } }} catch {}
 if(!(Test-Path -LiteralPath $i.D)){try {[PaThumb]::Save($i.S,$i.D,128) | Out-Null} catch {}}
}`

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
		if keep[strings.TrimSuffix(filepath.Base(f.p), ".jpg")] {
			continue
		}
		os.Remove(f.p)
		total -= f.size
	}
}

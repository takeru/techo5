//go:build !dot && !spot

package display

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/addonhost"
	"github.com/HuskerMinion/techo5/echod/internal/feature/video"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/gpu"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/touch"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func TestFitInside(t *testing.T) {
	for _, c := range []struct {
		size      image.Point
		box, want image.Rectangle
	}{
		{image.Pt(852, 480), image.Rect(262, 22, 934, 400), image.Rect(262, 22, 934, 400)}, // 16:9 in the television
		{image.Pt(640, 480), image.Rect(0, 0, 672, 378), image.Rect(84, 0, 588, 378)},
		{image.Pt(480, 960), image.Rect(0, 0, 100, 100), image.Rect(25, 0, 75, 100)},
	} {
		if got := fitInside(c.size, c.box); got != c.want {
			t.Errorf("fitInside(%v, %v) = %v, want %v", c.size, c.box, got, c.want)
		}
	}
}

// The add-on's face with its video in it: the slot is clear on the canvas, what comes after it is over the
// picture, the shot puts the picture there, and a tap on it is the add-on's.
func TestVideoSlotFace(t *testing.T) {
	previewFont(t)
	fh, d, _ := useFaceHost(t)
	sh := &fakeHost{tiles: []addonhost.ScreenTile{{ID: "cat", Name: "Cat"}}}
	useHost(t, sh)
	fh.mu.Lock()
	fh.addons = []addonhost.FaceAddon{{ID: "cat", Name: "Cat"}}
	fh.mu.Unlock()
	refreshAddonFaces()
	if err := config.Set().Screen().ClockStyle("addon:cat"); err != nil {
		t.Fatal(err)
	}
	was := videoSlotGPU
	videoSlotGPU = func(*Display) bool { return true }
	defer func() { videoSlotGPU = was }()

	tv := addonapi.CanvasSlot("tv", 262./960, 22./480, 672./960, 378./480, addonapi.Block{Type: addonapi.BlockVideo})
	tv.Press = true
	root := addonapi.Canvas("", "",
		tv,
		addonapi.CanvasSlot("title", 300./960, 330./480, 500./960, 60./480, addonapi.Text("ネコのうた"), "#ffffff"),
		addonapi.CanvasSlot("pause", 400./960, 404./480, 74./960, 74./480, addonapi.Button("pause", "", "mdi:pause")))
	at := time.Date(2026, 12, 30, 8, 0, 0, 0, time.Local)
	sh.set("cat", addonapi.OnPage, root, at)

	st := video.State{Phase: video.Playing, ID: 7, Origin: video.FromAddon, From: "cat", Frames: true, Hardware: true}
	s := scene{now: at, phase: "idle", style: styleFactsFor(clockStyle(), at), video: st}
	if got := d.videoSlotOwner(&s, st); got != "cat" {
		t.Fatalf("owner = %q", got)
	}
	if err := addonapi.ValidCanvas(root, addonapi.LookOptions{Width: showWide, Height: showHigh, Face: true, Full: true}, nil); err != nil {
		t.Fatalf("the page: %v", err)
	}
	for name, no := range map[string]video.State{
		"the cores' picture": {Phase: video.Playing, Origin: video.FromAddon, From: "cat", Frames: true},
		"another add-on's":   {Phase: video.Playing, Origin: video.FromAddon, From: "dog", Frames: true, Hardware: true},
		"Home Assistant's":   {Phase: video.Playing, Frames: true, Hardware: true},
	} {
		if got := d.videoSlotOwner(&s, no); got != "" {
			t.Errorf("%s video is shown in %q's page", name, got)
		}
	}
	// The video's sound is this player's own music: Now Playing must not take the page's place for it.
	wasState := videoStateNow
	defer func() { videoStateNow = wasState }()
	videoStateNow = func() video.State { return video.State{} }
	d.musicPendingStart(true)
	if !d.nowPlaying() {
		t.Fatal("music on its way does not bring Now Playing up")
	}
	videoStateNow = func() video.State { return st }
	if d.nowPlaying() {
		t.Fatal("Now Playing comes up over the page the video is in")
	}
	d.addonFaceScene(&s, true, at)
	if s.addonFace == nil {
		t.Fatal("no face")
	}
	s.videoIn = "cat"
	img := image.NewRGBA(image.Rect(0, 0, showWide, showHigh))
	d.r = newRenderer(img)
	if _, ok := d.videoSlotFrame(s, at); !ok {
		t.Fatal("the page was not drawn with its video")
	}
	box := image.Rect(262, 22, 934, 400)
	if d.vp.window != box || !d.videoPainting || d.vp.dark || d.videoOver != img.Rect {
		t.Fatalf("window %v painting %v dark %v over %v", d.vp.window, d.videoPainting, d.vp.dark, d.videoOver)
	}
	if c := img.RGBAAt(600, 100); c != (color.RGBA{}) {
		t.Errorf("in the slot: %v, want clear", c)
	}
	if c := img.RGBAAt(100, 300); c.A != 255 {
		t.Errorf("beside the slot: %v, want opaque", c)
	}

	const w, h = 320, 180
	pix := make([]byte, w*h*3/2)
	for i := range pix {
		pix[i] = 128
	}
	for i := range w * h {
		pix[i] = byte(60 + i%w/2)
	}
	d.vp.last = &video.Frame{Pix: pix, NV12: &gpu.MM21{BufW: w, BufH: h, Crop: image.Rect(0, 0, w, h), Dst: image.Rect(54, 0, 906, 480), BT709: true, Linear: true}}
	// Drawn again while the video goes on: beside the canvas, and then the same on it.
	first := append([]byte(nil), img.Pix...)
	clear(img.Pix)
	d.vp.lastID, d.slot.was, d.vp.window = st.ID, d.slot.on, image.Rectangle{}
	if _, ok := d.videoSlotFrame(s, at); !ok || d.slot.spare == nil || d.r.dst != img || d.vp.window != box || d.vp.same {
		t.Fatalf("drawn beside: ok %v window %v still %v", ok, d.vp.window, d.vp.same)
	}
	if !bytes.Equal(first, img.Pix) {
		t.Error("the page drawn beside the canvas is not the one drawn on it")
	}
	shot := d.vp.shot(nil, img)
	if p := os.Getenv("SLOT_PNG"); p != "" {
		f, _ := os.Create(p)
		_ = png.Encode(f, shot)
		f.Close()
	}
	if c := shot.RGBAAt(600, 100); c.R < 60 || c.A != 255 {
		t.Errorf("the picture in the slot: %v", c)
	}
	if shot.RGBAAt(100, 300) != img.RGBAAt(100, 300) {
		t.Error("the picture is outside its slot")
	}
	white := false
	for y := 330; y < 390; y++ {
		for x := 300; x < 800; x++ {
			white = white || shot.RGBAAt(x, y).R > 240
		}
	}
	if !white {
		t.Error("the title is not over the picture")
	}
	d.vp.last = nil

	for _, c := range []struct {
		id string
		at image.Point
	}{{"tv", image.Pt(600, 100)}, {"pause", image.Pt(437, 441)}} {
		d.addonFaceGesture(touch.Gesture{Kind: touch.Tap, X: c.at.X, Y: c.at.Y})
		if !sh.said("touch cat page " + c.id) {
			t.Errorf("a tap on %s did not reach the add-on: %v", c.id, sh.calls)
		}
	}

	// A swipe over the video is the add-on's: the clock style, and the video with it, stays.
	style := clockStyle()
	for _, k := range []touch.Kind{touch.SwipeLeft, touch.SwipeRight} {
		d.addonFaceGesture(touch.Gesture{Kind: k, X: 600, Y: 100})
	}
	if clockStyle() != style || !sh.said("swipe cat left") || !sh.said("swipe cat right") {
		t.Errorf("swiped: style %q, was %q, calls %v", clockStyle(), style, sh.calls)
	}

	// Something else on the screen: not painted there.
	s2 := s
	s2.addonFace = nil
	d.videoPainting = false
	if _, ok := d.videoSlotFrame(s2, at); ok || d.videoPainting {
		t.Error("the video was painted over another page")
	}
}

//go:build !dot && !spot

package display

import (
	"context"
	"image"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/feature/video"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// videoSlotGPU is whether the GPU draws the panel, which a video in a page needs; a variable for tests.
var videoSlotGPU = func(d *Display) bool { return d.dev != nil && d.dev.UsingGPU() }

// videoStateNow is the video player's state; a variable for tests.
var videoStateNow = func() video.State { return video.Get().State() }

// videoInFace is whether the video is one shown in the chosen add-on home face, which then stays up over
// the Now Playing page its sound would bring.
func (d *Display) videoInFace() bool {
	st := videoStateNow()
	return st.Active() && st.Phase != video.Asking && d.videoSlotOwner(&scene{}, st) != ""
}

// videoSlotOwner is the add-on whose page video st is shown in, or "": one the add-on started, with a video
// slot in its page, that page being the full-screen page up or the chosen home face, and the picture the
// hardware decoder's (not known before the first frame: until then the page waits with its slot black).
func (d *Display) videoSlotOwner(s *scene, st video.State) string {
	if st.Origin != video.FromAddon || st.Stream || st.From == "" || st.Frames && !st.Hardware || !videoSlotGPU(d) {
		return ""
	}
	h := addonHost()
	if h == nil {
		return ""
	}
	face, _ := addonFaceID(clockStyle())
	if page := s.addonPage; page != nil && page.id == st.From {
		if !page.full {
			return ""
		}
	} else if face != st.From {
		return ""
	}
	sc, ok := h.Scene(st.From, addonapi.OnPage)
	if !ok || sc.Root.VideoSlot() == nil {
		return ""
	}
	return st.From
}

// videoSlotFrame draws the page with the video in it and has the frame loop paint the picture under it.
// False when what this frame draws has no video slot in it, or the picture has not begun.
func (d *Display) videoSlotFrame(s scene, now time.Time) (time.Duration, bool) {
	if !s.video.Frames || s.addonPage == nil && s.addonFace == nil {
		return 0, false
	}
	at := d.drawSlotPage(s)
	if at.Empty() {
		return 0, false
	}
	d.deckDrawn, d.clockDrawn = "", "" // whatever comes after is drawn whole
	d.videoPainting, d.videoOver, d.vp.window = true, d.r.dst.Rect, at
	d.vp.forStream(s.video.ID, false)
	d.slot.on = slotShown{id: s.video.ID, at: at}
	d.answerVideoShots()
	// The page is drawn again when something wakes the loop (a finger, a new scene, a chip over it), and by
	// itself on the second, for its time and its timers.
	wait := time.Until(now.Truncate(time.Second).Add(time.Second))
	if s.showDrawer || s.showVolume || s.phase != "idle" {
		wait = min(wait, 100*time.Millisecond)
	}
	return max(wait, 10*time.Millisecond), true
}

// drawSlotPage draws the page and is where its video slot is. A page takes longer to draw than a frame of
// video lasts, so while the page before it has the same video on the panel, it is drawn beside the canvas
// and the video's frames go on under the old one until it is whole.
func (d *Display) drawSlotPage(s scene) image.Rectangle {
	d.r.videoThrough, d.r.videoAt = true, image.Rectangle{}
	defer func() { d.r.videoThrough = false }()
	was := d.slot.was
	if was.id != s.video.ID || was.at.Empty() || d.vp.last == nil || d.vp.lastID != was.id {
		d.r.draw(s)
		return d.r.videoAt
	}
	canvas := d.r.dst
	if d.slot.spare == nil || d.slot.spare.Rect != canvas.Rect {
		d.slot.spare = image.NewRGBA(canvas.Rect)
	}
	d.r.dst = d.slot.spare
	drawn := make(chan struct{})
	var failed any
	go func() {
		defer close(drawn)
		defer func() { failed = recover() }()
		d.r.draw(s)
	}()
	d.vp.window, d.vp.same = was.at, true
	for whole := false; !whole; {
		d.vp.paint(context.Background(), d.dev, drawn, time.Second, canvas.Rect)
		select {
		case <-drawn:
			whole = true
		case <-time.After(2 * time.Millisecond): // the video has just ended, or the page is very slow
		}
	}
	d.vp.same, d.r.dst = false, canvas
	if failed != nil {
		panic(failed)
	}
	for y := range canvas.Rect.Dy() {
		n := canvas.Rect.Dx() * 4
		copy(canvas.Pix[y*canvas.Stride:][:n], d.slot.spare.Pix[y*d.slot.spare.Stride:][:n])
	}
	return d.r.videoAt
}

// videoSlotUnseen has the frame loop take the video's frames without showing them.
func (d *Display) videoSlotUnseen() {
	if video.Get().State().Frames {
		d.videoPainting, d.vp.dark = true, true
	}
}

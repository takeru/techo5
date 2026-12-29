package addonapi

import "testing"

func TestVideoSlotScene(t *testing.T) {
	v := Block{Type: BlockVideo}
	tv := CanvasSlot("tv", 0.27, 0.05, 0.7, 0.78, v)
	tv.Press = true
	bar := CanvasSlot("title", 0.3, 0.7, 0.6, 0.1, Text("x"))
	root := Canvas("room", "", tv, bar)
	if err := ValidScene(OnPage, root, nil); err != nil {
		t.Fatal(err)
	}
	if s := root.VideoSlot(); s == nil || s.ID != "tv" || !root.pressedSlot("tv") {
		t.Fatalf("slot %+v", s)
	}
	two := Canvas("", "", tv, CanvasSlot("tv2", 0, 0, 0.1, 0.1, v))
	if ValidScene(OnPage, two, nil) == nil {
		t.Error("two videos were taken")
	}
	if ValidScene(OnPage, v, nil) == nil || ValidScene(OnPage, Block{Type: BlockColumn, Children: []Block{v}}, nil) == nil {
		t.Error("a video outside a canvas was taken")
	}
	if ValidScene(OnCard, v, nil) == nil {
		t.Error("a video on a card was taken")
	}
}

// A video goes under what the device draws over a page, so its slot may lie there; what is over it may not.
func TestVideoSlotUnderDeviceChrome(t *testing.T) {
	v := Block{Type: BlockVideo}
	opts := LookOptions{Width: 960, Height: 480, Face: true, Full: true}
	for name, tv := range map[string]Slot{
		"the TV":           CanvasSlot("tv", 262./960, 22./480, 672./960, 378./480, v),
		"the whole screen": CanvasSlot("tv", 0, 0, 1, 1, v),
	} {
		tv.Press = true
		slots := []Slot{tv}
		for i, id := range []string{"a", "b", "c", "d"} {
			s := CanvasSlot(id, 0.1+0.2*float64(i), 0.8, 0.1, 0.1, ImageNamed("k"))
			s.Press = true
			slots = append(slots, s)
		}
		if err := ValidCanvas(Canvas("", "", slots...), opts, nil); err != nil {
			t.Errorf("%s with four pressed pictures: %v", name, err)
		}
		if ValidCanvas(Canvas("", "", tv, CanvasSlot("x", 0.4, 0, 0.2, 0.05, Text("x"))), opts, nil) == nil {
			t.Errorf("%s: words over the status pill were taken", name)
		}
	}
}

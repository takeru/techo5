package addonapi

import "time"

// A video in the page (device.video_slot): a canvas slot holding {"type": "video"} is where the video the
// add-on plays itself (media.play, "kind": "video") is shown while that canvas is on the screen, as the
// add-on's home face or its full-screen page, in place of the whole screen. The slot's box may change
// while the video plays (scene.set), and slots after it in the canvas are drawn over the picture. With
// "press" on the slot a tap on the picture sends touch with the slot's id. The device draws no controls
// of its own over it: pausing, moving and stopping are the add-on's (media.pause, media.play with
// start_ms, media.stop).
//
// Only where the GPU shows a hardware decoder's frames (Device.VideoSlot); elsewhere the slot is black and
// the video takes the whole screen as before, as does a video the hardware decoder does not take.

// MediaSlotPlayBurst and MediaSlotPlayEvery bound media.play, instead of MediaPlayBurst and
// MediaPlayEvery, while the add-on's page has a video slot: a player with a next button.
const (
	MediaSlotPlayBurst = 10
	MediaSlotPlayEvery = 3 * time.Second
)

// VideoSlot is the slot of canvas root b that holds a video, or nil.
func (b *Block) VideoSlot() *Slot {
	if b == nil || b.Type != BlockCanvas {
		return nil
	}
	for i := range b.Slots {
		if b.Slots[i].Block.Type == BlockVideo {
			return &b.Slots[i]
		}
	}
	return nil
}

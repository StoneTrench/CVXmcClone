package client

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/backend/raylibbackend"
	"github.com/AllenDang/cimgui-go/imgui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var imguiRlBackend *raylibbackend.RaylibBackend

func imguiInit() {
	imguiRlBackend = raylibbackend.NewRaylibBackend()
	imguiCtx := imgui.CreateContext()
	imguiRlBackend.SetCustomContext(imguiCtx)
	imguiRlBackend.SetCustomFontAtlas(imgui.CurrentIO().Fonts())

	io := imgui.CurrentIO()
	io.SetBackendFlags(
		io.BackendFlags() | imgui.BackendFlagsRendererHasTextures,
	)
}
func imguiUpdate() {
	imguiRlBackend.NewFrame()
	imgui.NewFrame()
	if imgui.Begin("Debug") {
		imgui.Text(fmt.Sprintf("Mesh count: %d", len(meshDraw)))
		if imgui.Button("Take screenshot") {
			rl.TakeScreenshot("screenshot.png")
		}
	}
	imgui.End()

	imgui.Render()
	imguiRlBackend.Render(*imgui.CurrentDrawData())
}

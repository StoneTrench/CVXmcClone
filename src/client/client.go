// Package client is the entrypoint of client implementation.
package client

import (
	"context"
	"fmt"
	"image/png"
	"io/fs"
	"log/slog"
	"path"
	"time"

	"github.com/StoneTrench/CVXmcClone/src/game"
	"github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	vec "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
	"github.com/StoneTrench/CovarexEngine/engine/platform"
	"github.com/StoneTrench/CovarexEngine/engine/platform/wfs"
	"github.com/StoneTrench/CovarexEngine/engine/resources/assets"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var RegistryTextures = assets.NewRegistry[[4][2]float32]("textures")

var meshDraw []rl.Mesh
var meshMatrix []rl.Matrix
var meshingChannel = make(chan *MeshingJobResult, 50)
var chunkMaterial *rl.Material
var camera *rl.Camera

var rlLogger *slog.Logger

func raylib_trace_log_callback(level int, msg string) {
	if rlLogger == nil {
		return
	}

	switch rl.TraceLogLevel(level) {
	case rl.LogInfo:
		rlLogger.Info(msg)
	case rl.LogWarning:
		rlLogger.Warn(msg)
	case rl.LogError:
		rlLogger.Error(msg)
	case rl.LogFatal:
		rlLogger.Error(msg)
	default:
		rlLogger.Info(msg)
	}
}

func Init(fsys fs.FS, log *slog.Logger) error {
	err := game.Init(fsys, log.With("source", "Game"))
	if err != nil {
		return err
	}
	defer game.Close()

	rlLogger = log.With("source", "Raylib")

	game.ChunkGen.SignalDone.Subscribe(func(chunk_pos vec.Vec3[int32]) error {
		return game.ChunkGen.Pool.SubmitOrInline(0, func(ctx context.Context, worker uint) error {
			mesh, err := meshingJob(game.GameLevel, chunk_pos)
			if err != nil {
				return err
			}
			select {
			case <-ctx.Done():
			case meshingChannel <- &MeshingJobResult{pos: chunk_pos, msh: mesh}:
			}
			return nil
		})
	})

	go func() {
		for x := range int32(16) {
			for z := range int32(16) {
				for y := range int32(3) {
					e := vec.InitVec3(x-8, y-1, z-8)
					err := game.ChunkGen.Submit(e)
					if err != nil {
						log.Error(err.Error())
					}
				}
			}
		}
	}()

	rl.SetTraceLogCallback(raylib_trace_log_callback)
	rl.InitWindow(800, 600, platform.GetApplicationLabel())
	rl.SetExitKey(rl.KeyNull)
	rl.SetWindowState(rl.FlagWindowResizable)
	defer rl.CloseWindow()

	camera = &rl.Camera{
		Position:   rl.NewVector3(0, 0, 0),
		Target:     rl.NewVector3(0, 0, -1),
		Up:         rl.NewVector3(0, 1, 0),
		Projection: rl.CameraPerspective,
		Fovy:       45,
	}

	mat := rl.LoadMaterialDefault()
	chunkMaterial = &mat
	defer rl.UnloadMaterial(*chunkMaterial)
	tex, err := buildTextureAtlas(RegistryTextures, []string{
		"me.stonetrench.core",
		"me.stonetrench.core",
	}, []string{
		"stone",
		"dirt",
	}, []*rl.Image{
		rl.LoadImage("stone.png"),
		rl.LoadImage("dirt.png"),
	})
	if err != nil {
		return err
	}
	defer rl.UnloadTexture(tex)
	rl.GenTextureMipmaps(&tex)
	rl.SetTextureWrap(tex, rl.TextureWrapClamp)
	rl.SetMaterialTexture(chunkMaterial, rl.MapAlbedo, tex)

	atlasImg := *rl.LoadImageFromTexture(tex)
	rl.ExportImage(atlasImg, "atlas.png")
	rl.UnloadImage(&atlasImg)

	// rl.SetTargetFPS(60)
	rl.DisableCursor()

	for !rl.WindowShouldClose() {
		update(fsys, log)
	}

	for i := range meshDraw {
		rl.UnloadMesh(&meshDraw[i])
	}

	return nil
}

func takeScreenshot(fsys fs.FS) error {
	rlimg := rl.LoadImageFromScreen()
	if rlimg == nil {
		return fmt.Errorf("image was nil")
	}
	folder := "screenshots"
	if err := wfs.MkdirAll(fsys, folder); err != nil {
		return err
	}
	name := fmt.Sprintf("screenshot_%s.png", time.Now().Format(wfs.StampFileTime))
	file, err := wfs.CreateUnique(fsys, path.Join(folder, name))
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, rlimg.ToImage())
}

func update(fsys fs.FS, log *slog.Logger) {
	if rl.IsKeyPressed(rl.KeyF2) {
		if err := takeScreenshot(fsys); err != nil {
			log.Info("failed to take screenshot", "error", err)
		}
	}
	if rl.IsKeyPressed(rl.KeyOne) {
		rl.EnableWireMode()
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		rl.DisableWireMode()
	}

	rl.UpdateCamera(camera, rl.CameraFree)

	rl.BeginDrawing()
	{
		rl.ClearBackground(rl.SkyBlue)

		rl.BeginMode3D(*camera)
		{
			for i := range meshDraw {
				rl.DrawMesh(meshDraw[i], *chunkMaterial, meshMatrix[i])
			}
			// rl.DrawGrid(100, 1)
		}
		rl.EndMode3D()
	}
	rl.DrawText(fmt.Sprintf("fps: %d", rl.GetFPS()), 0, 0, 20, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("chunks to upload: %d", len(meshingChannel)), 0, 20, 20, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("jobs queued: %d", game.ChunkGen.Pool.JobCount()), 0, 40, 20, rl.RayWhite)
	drawCoordinateGizmo(*camera)

	rl.EndDrawing()

	const MaxChunkIterations = 1
	for i := 0; i < MaxChunkIterations; i++ {
		select {
		case res := <-meshingChannel:
			rl.UploadMesh(&res.msh, false)
			meshDraw = append(meshDraw, res.msh)
			t := vec.InitMat4x4Translation(vec.CastVec3[float32](gametypes.ChunkToWorld(res.pos)).Scale(gametypes.OBJECT_VOXEL_SIZE))
			meshMatrix = append(meshMatrix, rl.NewMatrix(t.Unpack()))
		default:
			i = MaxChunkIterations
		}
	}
}

func drawCoordinateGizmo(cam rl.Camera3D) {
	forward := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, cam.Up))
	up := rl.Vector3CrossProduct(right, forward)

	padding := float32(35)
	size := float32(30)
	center := rl.NewVector2(
		float32(rl.GetScreenWidth())-padding,
		padding,
	)

	x := rl.Vector3DotProduct(rl.NewVector3(1, 0, 0), right)
	y := rl.Vector3DotProduct(rl.NewVector3(1, 0, 0), up)
	rl.DrawLineEx(center, rl.NewVector2(center.X+x*size, center.Y-y*size), 3, rl.Red)

	x = rl.Vector3DotProduct(rl.NewVector3(0, 1, 0), right)
	y = rl.Vector3DotProduct(rl.NewVector3(0, 1, 0), up)
	rl.DrawLineEx(center, rl.NewVector2(center.X+x*size, center.Y-y*size), 3, rl.Green)

	x = rl.Vector3DotProduct(rl.NewVector3(0, 0, 1), right)
	y = rl.Vector3DotProduct(rl.NewVector3(0, 0, 1), up)
	rl.DrawLineEx(center, rl.NewVector2(center.X+x*size, center.Y-y*size), 3, rl.Blue)
}

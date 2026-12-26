// Package client is the entrypoint of client implementation.
package client

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/StoneTrench/CVXmcClone/src/game"
	"github.com/StoneTrench/CVXmcClone/src/game/gametypes"
	vec "github.com/StoneTrench/CovarexEngine/engine/core/math/vector"
	"github.com/StoneTrench/CovarexEngine/engine/platform"
	"github.com/StoneTrench/CovarexEngine/engine/systems/workers"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var meshDraw []rl.Mesh
var meshMatrix []rl.Matrix

func raylib_trace_log_callback(level int, msg string) {
	// return

	msg = fmt.Sprintf("(RayLib) %s", msg)

	switch rl.TraceLogLevel(level) {
	case rl.LogInfo:
		slog.Info(msg)
	case rl.LogWarning:
		slog.Warn(msg)
	case rl.LogError:
		slog.Error(msg)
	case rl.LogFatal:
		slog.Error(msg)
	default:
		slog.Info(fmt.Sprintf("(Unknown TraceLogLevel) %s", msg))
	}
}

func Init(fsys fs.FS) error {
	err := game.Init(fsys)
	if err != nil {
		return err
	}
	defer game.Close()

	// imguiInit()

	meshingChannel := make(chan *MeshingJobResult, 50)
	meshingPool := workers.NewPool(game.CTX, 32, 0)
	meshingPool.SignalError.Subscribe(func(e error) {
		slog.Error(e.Error())
	})
	defer meshingPool.CloseImmediate()

	game.ChunkGen.SignalDone.Subscribe(func(chunk_pos vec.Vec3[int32]) {
		err := meshingPool.Submit(func(ctx context.Context, worker uint) error {
			mesh, err := meshChunk(game.GameLevel, chunk_pos, game.RegistryBlocks)
			if err != nil {
				return err
			}
			select {
			case <-ctx.Done():
			case meshingChannel <- &MeshingJobResult{pos: chunk_pos, msh: mesh}:
			}
			return nil
		})
		if err != nil {
			slog.Error(err.Error())
		}
	})

	go func() {
		for x := range int32(16) {
			for z := range int32(16) {
				for y := range int32(3) {
					e := vec.InitVec3(x-8, y-1, z-8)
					// slog.Info("submitting for generation", "chunk_pos", e.String())
					err := game.ChunkGen.Submit(e)
					if err != nil {
						slog.Error(err.Error())
					}
				}
			}
		}
	}()

	rl.SetTraceLogCallback(raylib_trace_log_callback)
	rl.InitWindow(800, 600, platform.GetApplicationLabel())
	defer rl.CloseWindow()

	cam := rl.Camera{
		Position:   rl.NewVector3(0, 0, 0),
		Target:     rl.NewVector3(0, 0, -1),
		Up:         rl.NewVector3(0, 1, 0),
		Projection: rl.CameraPerspective,
		Fovy:       45,
	}

	mat := rl.LoadMaterialDefault()
	defer rl.UnloadMaterial(mat)
	tex := rl.LoadTexture("texture.png")
	defer rl.UnloadTexture(tex)
	rl.SetMaterialTexture(&mat, rl.MapAlbedo, tex)

	// rl.SetTargetFPS(60)
	rl.DisableCursor()

	update := func() {
		const MAX_CHUNKING = 1

		for i := 0; i < MAX_CHUNKING; i++ {
			select {
			case res := <-meshingChannel:
				rl.UploadMesh(&res.msh, false)
				meshDraw = append(meshDraw, res.msh)
				t := vec.InitMat4x4Translation(vec.CastVec3[float32](gametypes.ChunkToWorld(res.pos)).Scale(gametypes.OBJECT_VOXEL_SIZE))
				meshMatrix = append(meshMatrix, rl.NewMatrix(t.Unpack()))
			default:
				i = MAX_CHUNKING
			}
		}

		// imguiUpdate()

		if rl.IsKeyDown(rl.KeyF2) {
			rl.TakeScreenshot("screenshot.png")
		}
		// if rl.IsKeyDown(rl.KeyLeftAlt) {
		// 	rl.EnableCursor()
		// } else {
		// 	rl.DisableCursor()
		// }

		rl.UpdateCamera(&cam, rl.CameraFree)

		rl.BeginDrawing()
		{
			rl.ClearBackground(rl.RayWhite)

			rl.BeginMode3D(cam)
			{
				for i := range meshDraw {
					rl.DrawMesh(meshDraw[i], mat, meshMatrix[i])
				}
				rl.DrawGrid(100, 1)
			}
			rl.EndMode3D()
		}
		drawCoordinateGizmo(cam)

		rl.EndDrawing()
	}

	rl.SetMain(update)
	// rl.SetMainLoop(update)
	for !rl.WindowShouldClose() {
		update()
	}

	for i := range meshDraw {
		rl.UnloadMesh(&meshDraw[i])
	}

	return nil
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

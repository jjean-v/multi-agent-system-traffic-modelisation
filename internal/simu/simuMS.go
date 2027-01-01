package simu

import (
	"fmt"
	"project/internal/com"
)

type SimuMicroService struct {
	simu *Simulation
	in   chan com.SimuRequest
}

func NewSimuMicroService(simu *Simulation, in chan com.SimuRequest) *SimuMicroService {
	return &SimuMicroService{simu, in}
}

func (sms *SimuMicroService) run() {
	for {
		req := <-sms.in

		switch req.Type {
		case com.SIMU_AddRoad:
			p, ok := req.Data.(com.AddRoadParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid AddRoadParams")
				continue
			}
			road := sms.simu.AddRoad(p.InID, p.OutID)
			if road == nil {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Failed to create road")
				continue
			}
			req.Out <- *com.NewSimuResponse(com.SimuObjectCreated, road)

		case com.SIMU_AddRoundabout:
			p, ok := req.Data.(com.AddRoundaboutParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid AddRoundaboutParams")
				continue
			}
			path := p.Path
			if path == "" {
				path = DefaultRoundaboutPath
			}
			rb, err := sms.simu.AddRoundaboutFromFile(path, p.Pos)
			if err != nil {
				req.Out <- *com.NewSimuResponse(com.SimuError, err.Error())
				continue
			}
			req.Out <- *com.NewSimuResponse(com.SimuObjectCreated, rb)

		case com.SIMU_AddRoadSign:
			p, ok := req.Data.(com.AddRoadSignParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid AddRoadSignParams")
				continue
			}
			rs := sms.simu.AddRoadSign(p.Pos, p.ArcID, p.Tags...)
			if rs == nil {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Failed to create road sign")
				continue
			}
			req.Out <- *com.NewSimuResponse(com.SimuObjectCreated, rs)

		case com.SIMU_PlaceRoadSignNear:
			p, ok := req.Data.(com.PlaceRoadSignNearParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid PlaceRoadSignNearParams")
				continue
			}
			rs := sms.simu.PlaceRoadSignNear(p.Pos, p.MaxDist, p.Tags...)
			if rs == nil {
				req.Out <- *com.NewSimuResponse(com.SimuError, "No arc found near position")
				continue
			}
			req.Out <- *com.NewSimuResponse(com.SimuObjectCreated, rs)

		case com.SIMU_MoveObject:
			p, ok := req.Data.(com.MoveObjectParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid MoveObjectParams")
				continue
			}
			if !sms.simu.MoveObject(p.ID, p.Pos) {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Failed to move object")
				continue
			}
			req.Out <- *com.NewSimuResponse(com.SimuOK, true)

		case com.SIMU_CreateTrafficLightGroup:
			p, ok := req.Data.(com.CreateTrafficLightGroupParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid CreateTrafficLightGroupParams")
				continue
			}
			g := sms.simu.CreateTrafficLightGroup(p.Name, p.Green, p.Orange, p.AllRed, p.Phases...)
			if g == nil {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Failed to create traffic light group")
				continue
			}
			req.Out <- *com.NewSimuResponse(com.SimuObjectCreated, g)

		case com.SIMU_AddWall:
			p, ok := req.Data.(com.AddWallParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid AddWallParams")
				continue
			}
			wall := sms.simu.AddWall(p.Pos, p.Width, p.Height)
			req.Out <- *com.NewSimuResponse(com.SimuObjectCreated, wall)

		case com.SIMU_RemoveObject:
			p, ok := req.Data.(com.RemoveObjectParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid RemoveObjectParams")
				continue
			}
			removed := sms.simu.RemoveObject(p.ID)
			req.Out <- *com.NewSimuResponse(com.SimuObjectRemoved, removed)

		case com.SIMU_GetObjects:
			req.Out <- *com.NewSimuResponse(com.SimuObjectsList, sms.simu.GetObjects())

		case com.SIMU_InitAgents:
			p, ok := req.Data.(com.InitAgentsParams)
			if !ok {
				req.Out <- *com.NewSimuResponse(com.SimuError, "Invalid InitAgentsParams")
				continue
			}
			sms.simu.InitAgents(p.NbCars, p.NbPedestrians, p.EnvChan)
			req.Out <- *com.NewSimuResponse(com.SimuOK, len(sms.simu.GetAgents()))

		case com.SIMU_Start:
			fps := 30
			if p, ok := req.Data.(com.StartSimuParams); ok && p.FPS > 0 {
				fps = p.FPS
			}
			sms.simu.Start(fps)
			req.Out <- *com.NewSimuResponse(com.SimuOK, "Simulation started")

		case com.SIMU_Stop:
			sms.simu.Stop()
			req.Out <- *com.NewSimuResponse(com.SimuOK, "Simulation stopped")

		default:
			req.Out <- *com.NewSimuResponse(com.SimuUnknownRequest, fmt.Sprintf("Unknown simu request type: %v", req.Type))
		}
	}
}

func (sms *SimuMicroService) Start() {
	go sms.run()
}

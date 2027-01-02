package simu

import (
	"fmt"
	"project/internal/com"
	"slices"
	"time"
)

type SimuMicroService struct {
	simu   *Simulation
	in     chan com.SimuRequest
	ticker *time.Ticker
	tickCh <-chan time.Time
}

func NewSimuMicroService(simu *Simulation, in chan com.SimuRequest) *SimuMicroService {
	return &SimuMicroService{simu: simu, in: in}
}

func (sms *SimuMicroService) startTicker(fps int) {
	if sms.simu.running {
		return
	}
	if fps <= 0 {
		fps = 30
	}
	sms.simu.running = true
	sms.simu.lastTick = time.Now()
	sms.ticker = time.NewTicker(time.Second / time.Duration(fps))
	sms.tickCh = sms.ticker.C
}

func (sms *SimuMicroService) stopTicker() {
	if !sms.simu.running {
		return
	}
	sms.simu.running = false
	if sms.ticker != nil {
		sms.ticker.Stop()
		sms.ticker = nil
		sms.tickCh = nil
	}
}

func (sms *SimuMicroService) handleRequest(req com.SimuRequest) com.SimuResponse {
	switch req.Type {
	case com.SIMU_AddNode:
		p, ok := req.Data.(com.AddNodeParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddNodeParams")
		}
		node := sms.simu.AddNode(p.X, p.Y, p.Radius)
		for _, tag := range p.Tags {
			node.AddTag(tag)
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, node)

	case com.SIMU_AddArc:
		p, ok := req.Data.(com.AddArcParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddArcParams")
		}
		arc := sms.simu.AddArc(p.InID, p.OutID)
		if arc == nil {
			return *com.NewSimuResponse(com.SimuError, "Failed to create arc")
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, arc)

	case com.SIMU_AddPedestrianNode:
		p, ok := req.Data.(com.AddNodeParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddNodeParams")
		}
		node := sms.simu.AddPedestrianNode(p.X, p.Y, p.Radius)
		for _, tag := range p.Tags {
			node.AddTag(tag)
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, node)

	case com.SIMU_AddPedestrianArc:
		p, ok := req.Data.(com.AddArcParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddArcParams")
		}
		arc := sms.simu.AddPedestrianArc(p.InID, p.OutID)
		if arc == nil {
			return *com.NewSimuResponse(com.SimuError, "Failed to create pedestrian arc")
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, arc)

	case com.SIMU_LoadGraphs:
		p, ok := req.Data.(com.LoadGraphsParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid LoadGraphsParams")
		}
		if !sms.simu.LoadGraphs(p.Car, p.Pedestrian) {
			return *com.NewSimuResponse(com.SimuError, "At least one graph (car or pedestrian) is required")
		}
		return *com.NewSimuResponse(com.SimuDone, true)

	case com.SIMU_AddRoad:
		p, ok := req.Data.(com.AddRoadParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddRoadParams")
		}
		road := sms.simu.AddRoad(p.InID, p.OutID)
		if road == nil {
			return *com.NewSimuResponse(com.SimuError, "Failed to create road")
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, road)

	case com.SIMU_AddRoundabout:
		p, ok := req.Data.(com.AddRoundaboutParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddRoundaboutParams")
		}
		path := p.Path
		if path == "" {
			path = DefaultRoundaboutPath
		}
		rb, err := sms.simu.AddRoundaboutFromFile(path, p.Pos)
		if err != nil {
			return *com.NewSimuResponse(com.SimuError, err.Error())
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, rb)

	case com.SIMU_AddRoadSign:
		p, ok := req.Data.(com.AddRoadSignParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddRoadSignParams")
		}
		rs := sms.simu.AddRoadSign(p.Pos, p.ArcID, p.Tags...)
		if rs == nil {
			return *com.NewSimuResponse(com.SimuError, "Failed to create road sign")
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, rs)

	case com.SIMU_PlaceRoadSignNear:
		p, ok := req.Data.(com.PlaceRoadSignNearParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid PlaceRoadSignNearParams")
		}
		rs := sms.simu.PlaceRoadSignNear(p.Pos, p.MaxDist, p.Tags...)
		if rs == nil {
			return *com.NewSimuResponse(com.SimuError, "No arc found near position")
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, rs)

	case com.SIMU_MoveObject:
		p, ok := req.Data.(com.MoveObjectParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid MoveObjectParams")
		}
		if !sms.simu.MoveObject(p.ID, p.Pos) {
			return *com.NewSimuResponse(com.SimuError, "Failed to move object")
		}
		return *com.NewSimuResponse(com.SimuDone, true)

	case com.SIMU_CreateTrafficLightGroup:
		p, ok := req.Data.(com.CreateTrafficLightGroupParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid CreateTrafficLightGroupParams")
		}
		g := sms.simu.CreateTrafficLightGroup(p.Name, p.Green, p.Orange, p.AllRed, p.Phases...)
		if g == nil {
			return *com.NewSimuResponse(com.SimuError, "Failed to create traffic light group")
		}
		return *com.NewSimuResponse(com.SimuObjectCreated, g)

	case com.SIMU_AddWall:
		p, ok := req.Data.(com.AddWallParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid AddWallParams")
		}
		wall := sms.simu.AddWall(p.Pos, p.Width, p.Height)
		return *com.NewSimuResponse(com.SimuObjectCreated, wall)

	case com.SIMU_RemoveObject:
		p, ok := req.Data.(com.RemoveObjectParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid RemoveObjectParams")
		}
		removed := sms.simu.RemoveObject(p.ID)
		return *com.NewSimuResponse(com.SimuObjectRemoved, removed)

	case com.SIMU_GetObjects:
		return *com.NewSimuResponse(com.SimuObjectsList, slices.Clone(sms.simu.GetObjects()))

	case com.SIMU_InitAgents:
		p, ok := req.Data.(com.InitAgentsParams)
		if !ok {
			return *com.NewSimuResponse(com.SimuError, "Invalid InitAgentsParams")
		}
		sms.simu.InitAgents(p.NbCars, p.NbPedestrians, p.EnvChan)
		return *com.NewSimuResponse(com.SimuOK, len(sms.simu.GetAgents()))

	case com.SIMU_DeleteNode, com.SIMU_DeleteArc, com.SIMU_DeleteGraph:
		p, ok := req.Data.(com.DeleteParams)
		gr := &sms.simu.graph
		if p.Pedestrian {
			gr = sms.simu.pedestrianGraph
		}
		if !ok || gr == nil {
			return *com.NewSimuResponse(com.SimuError, "Invalid delete request")
		}
		switch req.Type {
		case com.SIMU_DeleteNode:
			gr.DeleteNode(p.ID)
		case com.SIMU_DeleteArc:
			gr.DeleteArc(p.ID)
		default:
			gr.DeleteGraph()
		}
		sms.simu.CleanupOrphans()
		return *com.NewSimuResponse(com.SimuDone, true)

	case com.SIMU_Start:
		fps := 30
		if p, ok := req.Data.(com.StartSimuParams); ok && p.FPS > 0 {
			fps = p.FPS
		}
		sms.startTicker(fps)
		return *com.NewSimuResponse(com.SimuOK, "Simulation started")

	case com.SIMU_Stop:
		sms.stopTicker()
		return *com.NewSimuResponse(com.SimuOK, "Simulation stopped")

	default:
		return *com.NewSimuResponse(com.SimuUnknownRequest, fmt.Sprintf("Unknown simu request type: %v", req.Type))
	}
}

func (sms *SimuMicroService) run() {
	for {
		select {
		case req := <-sms.in:
			resp := sms.handleRequest(req)
			req.Out <- resp
		case <-sms.tickCh:
			dt := sms.simu.ComputeDeltaTime()
			sms.simu.Step(dt)
		}
	}
}

func (sms *SimuMicroService) Start() {
	go sms.run()
}

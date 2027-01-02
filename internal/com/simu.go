package com

import (
	"project/internal/graph"
	"project/internal/obj"
)

type SimuRequestType int
type SimuResponseType int

const (
	SIMU_AddRoad SimuRequestType = iota
	SIMU_AddNode
	SIMU_AddArc
	SIMU_AddPedestrianNode
	SIMU_AddPedestrianArc
	SIMU_LoadGraphs
	SIMU_AddRoundabout
	SIMU_AddRoadSign
	SIMU_PlaceRoadSignNear
	SIMU_AddWall
	SIMU_MoveObject
	SIMU_CreateTrafficLightGroup
	SIMU_RemoveObject
	SIMU_GetObjects
	SIMU_InitAgents
	SIMU_DeleteNode
	SIMU_DeleteArc
	SIMU_DeleteGraph
	SIMU_Start
	SIMU_Stop
)

const (
	SimuObjectCreated SimuResponseType = iota
	SimuObjectRemoved
	SimuObjectsList
	SimuOK
	SimuDone
	SimuError
	SimuUnknownRequest
)

type SimuResponse struct {
	Type SimuResponseType
	Data any
}

func NewSimuResponse(Type SimuResponseType, Data any) *SimuResponse {
	return &SimuResponse{Type, Data}
}

type SimuRequest struct {
	Type SimuRequestType
	Out  chan<- SimuResponse
	Data any
}

func NewSimuRequest(Type SimuRequestType, Out chan<- SimuResponse, Data any) *SimuRequest {
	return &SimuRequest{Type, Out, Data}
}

// Paramètres envoyés par la GUI pour chaque requête de simulation

type AddRoadParams struct {
	InID  uint
	OutID uint
}

type AddNodeParams struct {
	X      int
	Y      int
	Radius uint
	Tags   []string
}

type AddArcParams struct {
	InID  uint
	OutID uint
}

type LoadGraphsParams struct {
	Car        *graph.GraphData
	Pedestrian *graph.GraphData
}

type AddRoundaboutParams struct {
	Pos  graph.Vec2f
	Path string // si vide, utilise le rond-point par défaut
}

type AddRoadSignParams struct {
	Pos   graph.Vec2f
	ArcID uint
	Tags  []obj.Tag
}

type PlaceRoadSignNearParams struct {
	Pos     graph.Vec2f
	MaxDist float32
	Tags    []obj.Tag
}

type MoveObjectParams struct {
	ID  int
	Pos graph.Vec2f
}

type CreateTrafficLightGroupParams struct {
	Name   string
	Green  float64
	Orange float64
	AllRed float64
	Phases [][]int
}

type AddWallParams struct {
	Pos    graph.Vec2f
	Width  float32
	Height float32
}

type RemoveObjectParams struct {
	ID int
}

type InitAgentsParams struct {
	NbCars        int
	NbPedestrians int
	EnvChan       chan EnvRequest
}

type DeleteParams struct {
	ID         uint
	Pedestrian bool
}

type StartSimuParams struct {
	FPS int // ex: 30 ou 60
}

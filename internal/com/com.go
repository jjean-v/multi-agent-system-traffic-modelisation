package com

type messageType int
type requestType int
type responseType int

const (
	Mess1 messageType = iota
	Mess2
)

const (
	GET_AgentsAroundMe requestType = iota
	GET_AgentsInMyFov
	GET_ObjectsAroundMe
	GET_ObjectsInMyFov
	GET_ClosestPedestrianNode
	GET_ClosestCarNode
	GET_AgentAt
)

const (
	AgentsAroundMe responseType = iota
	AgentsInMyFov
	ObjectsAroundMe
	ObjectsInMyFov
	ClosestPedestrianNode
	ClosestCarNode
	AgentAt
	SummaryError
	UnknownRequest
)

type Message struct {
	Type messageType
	Txt  string
}

type EnvResponse struct {
	Type responseType
	Data any
}

func NewEnvResponse(Type responseType, Data any) *EnvResponse {
	return &EnvResponse{Type, Data}
}

type EnvRequest struct {
	ID      int
	Type    requestType
	Out     chan<- EnvResponse
	Summary any
}

func NewEnvRequest(ID int, Type requestType, Out chan<- EnvResponse, Summary any) *EnvRequest {
	return &EnvRequest{ID, Type, Out, Summary}
}

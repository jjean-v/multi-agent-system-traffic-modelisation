package com

type MessageType int
type RequestType int
type ResponseType int

const (
	Mess1 MessageType = iota
	Mess2
)

const (
	GET_AgentsAroundMe RequestType = iota
	GET_AgentsInMyFov
	GET_ObjectsAroundMe
	GET_ObjectsInMyFov
	GET_ClosestPedestrianNode
	GET_ClosestCarNode
	GET_AgentAt
)

const (
	AgentsAroundMe ResponseType = iota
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
	Type MessageType
	Txt  string
}

type EnvResponse struct {
	Type ResponseType
	Data any
}

func NewEnvResponse(Type ResponseType, Data any) *EnvResponse {
	return &EnvResponse{Type, Data}
}

type EnvRequest struct {
	ID      int
	Type    RequestType
	Out     chan<- EnvResponse
	Summary any
}

func NewEnvRequest(ID int, Type RequestType, Out chan<- EnvResponse, Summary any) *EnvRequest {
	return &EnvRequest{ID, Type, Out, Summary}
}

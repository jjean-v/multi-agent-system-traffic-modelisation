package com

type ReportType int
type OrderType int
type RequestType int
type ResponseType int

const (
	Done ReportType = iota
)

const (
	Play OrderType = iota
	Stop
)

const (
	GET_AgentsAroundMe RequestType = iota
	GET_AgentsInMyFov
	GET_ObjectsAroundMe
	GET_ObjectsInMyFov
	GET_ClosestPedestrianNode
	GET_ClosestCarNode
	GET_AgentAt
	GET_ClosestArc
)

const (
	AgentsAroundMe ResponseType = iota
	AgentsInMyFov
	ObjectsAroundMe
	ObjectsInMyFov
	ClosestPedestrianNode
	ClosestCarNode
	AgentAt
	ClosestArc
	SummaryError
	UnknownRequest
)

type Report struct {
	Type ReportType
}

func NewReport(reportType ReportType) Report {
	return Report{reportType}
}

type Order struct {
	Type OrderType
	Out  chan<- Report
}

func NewOrder(orderType OrderType, out chan<- Report) Order {
	return Order{orderType, out}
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

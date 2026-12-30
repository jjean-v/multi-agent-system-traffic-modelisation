package env

import (
	"fmt"
	"project/internal/com"
)

type EnvMicroService struct {
	env *Environment

	in chan com.EnvRequest
}

func NewEnvMicroService(env *Environment, in chan com.EnvRequest) *EnvMicroService {
	return &EnvMicroService{env, in}
}

func (ems *EnvMicroService) run() {
	for {
		req := <-ems.in

		switch req.Type {
		case com.GET_AgentsAroundMe:
			aBS, ok := req.Summary.(com.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.AgentsAroundMe, ems.env.GetAgentsAroundMe(aBS.Id, aBS.Pos))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_AgentsInMyFov:
			aBS, ok := req.Summary.(com.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.AgentsInMyFov, ems.env.GetAgentsISee(aBS.Id, aBS.Pos, aBS.Speed, aBS.FieldOfVision))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ObjectsAroundMe:
			aBS, ok := req.Summary.(com.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ObjectsAroundMe, ems.env.GetObjectsAroundMe(aBS.Pos))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ObjectsInMyFov:
			aBS, ok := req.Summary.(com.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ObjectsInMyFov, ems.env.GetObjectsISee(aBS.Pos, aBS.Speed, aBS.FieldOfVision))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ClosestPedestrianNode:
			aBS, ok := req.Summary.(com.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ClosestPedestrianNode, ems.env.GetClosestPedestrianNode(aBS.Pos))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ClosestCarNode:
			aBS, ok := req.Summary.(com.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ClosestCarNode, ems.env.GetClosestCarNode(aBS.Pos))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_AgentAt:
			s, ok := req.Summary.(com.AgentAtSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.AgentAt, ems.env.IsThereAgent(s.Pos.GetX(), s.Pos.GetY(), s.Radius))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		default:
			req.Out <- *com.NewEnvResponse(com.UnknownRequest, fmt.Sprintf("Unknown request type: %v", req.Type))
		}
	}
}

func (ems *EnvMicroService) Start() {
	go ems.run()
}

package env

import (
	"fmt"
	"project/internal/agt"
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
			bAS, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.AgentsAroundMe, ems.env.GetAgentsAroundMe(bAS.GetId(), bAS.GetPos()))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_AgentsInMyFov:
			bAS, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.AgentsInMyFov, ems.env.GetAgentsISee(bAS.GetId(), bAS.GetPos(), bAS.GetSpeed(), bAS.GetFieldOfVision()))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ObjectsAroundMe:
			bAS, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ObjectsAroundMe, ems.env.GetObjectsAroundMe(bAS.GetPos()))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ObjectsInMyFov:
			bAS, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ObjectsInMyFov, ems.env.GetObjectsISee(bAS.GetPos(), bAS.GetSpeed(), bAS.GetFieldOfVision()))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ClosestPedestrianNode:
			bAS, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ClosestPedestrianNode, ems.env.GetClosestPedestrianNode(bAS.GetPos()))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_ClosestCarNode:
			bAS, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				req.Out <- *com.NewEnvResponse(com.ClosestCarNode, ems.env.GetClosestCarNode(bAS.GetPos()))
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}

		case com.GET_AgentAt:
			s, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				if a := ems.env.IsThereAgent(s.GetPos().GetX(), s.GetPos().GetY(), s.GetFieldOfVision().GetRadius()); a != nil {
					req.Out <- *com.NewEnvResponse(com.AgentAt, a)
				} else {
					req.Out <- *com.NewEnvResponse(com.AgentAt, nil)
				}
			} else {
				req.Out <- *com.NewEnvResponse(com.SummaryError, "Summary isn't valid")
			}
		case com.GET_ClosestArc:
			bAS, ok := req.Summary.(agt.BaseAgentSummary)
			if ok {
				arc, _ := ems.env.carGraph.GetClosestArc(bAS.GetPos())
				req.Out <- *com.NewEnvResponse(com.ClosestArc, arc.GetId())
			}

		default:
			req.Out <- *com.NewEnvResponse(com.UnknownRequest, fmt.Sprintf("Unknown request type: %v", req.Type))
		}
	}
}

func (ems *EnvMicroService) Start() {
	go ems.run()
}

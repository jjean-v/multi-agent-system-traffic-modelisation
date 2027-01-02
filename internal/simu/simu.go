package simu

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"project/internal/agt"
	"project/internal/com"
	"project/internal/env"
	"project/internal/graph"
	"project/internal/obj"
	"project/internal/utils"
	"slices"
	"time"
)

const DefaultRoundaboutPath = "assets/roundabout_4way.json"

type Updatable interface {
	Update(dt float64)
}

type Simulation struct {
	graph            graph.Graph
	pedestrianGraph  *graph.Graph
	objects          []obj.Object
	nextObjectID     int
	lightGroups      []*TrafficLightGroup
	nextLightGroupID int
	agents           []agt.Agent
	agentInboxes     []chan com.Order
	agentOutboxes    []chan com.Report
	nextAgentID      int
	env              *env.Environment
	running          bool
	lastTick         time.Time
	stopChan         chan struct{}
}

func NewSimulation() *Simulation {
	return &Simulation{
		graph:       graph.NewGraph(),
		objects:     make([]obj.Object, 0),
		lightGroups: make([]*TrafficLightGroup, 0),
		agents:      make([]agt.Agent, 0),
	}
}

func (s *Simulation) GetGraph() *graph.Graph {
	return &s.graph
}

func (s *Simulation) SetPedestrianGraph(g *graph.Graph) {
	s.pedestrianGraph = g
	s.SyncEnvironment()
}

func (s *Simulation) LoadGraphs(car *graph.GraphData, pedestrian *graph.GraphData) bool {
	if car == nil && pedestrian == nil {
		return false
	}
	if car != nil {
		s.graph = graph.GraphFromData(*car)
		s.objects = make([]obj.Object, 0)
		s.nextObjectID = 0
		s.lightGroups = make([]*TrafficLightGroup, 0)
		s.nextLightGroupID = 0
	}
	if pedestrian != nil {
		g := graph.GraphFromData(*pedestrian)
		if s.pedestrianGraph == nil {
			s.pedestrianGraph = &g
		} else {
			*s.pedestrianGraph = g
		}
	}
	s.SyncEnvironment()
	return true
}

func (s *Simulation) GetPedestrianGraph() *graph.Graph {
	return s.pedestrianGraph
}

func (s *Simulation) GetAgents() []agt.Agent {
	return s.agents
}

// Provisoire, juste pour qu'on puisse lui donner les agents crées dans le main
func (s *Simulation) SetAgent(agents []agt.Agent) {
	s.agents = agents
}

func (s *Simulation) AttachEnvironment(e *env.Environment) {
	s.env = e
	s.SyncEnvironment()
}

func (s *Simulation) GetEnvironment() *env.Environment {
	return s.env
}

func (s *Simulation) SyncEnvironment() {
	if s.env == nil {
		return
	}
	s.env.SetCarGraph(&s.graph)
	s.env.SetPedestrianGraph(s.pedestrianGraph)
	s.env.SetObjects(s.objects)
	s.env.SetAgents(s.agents)
}

func (s *Simulation) CreateEnvironment(mapSize graph.Vec2f, agents []agt.Agent, pedestrianGraph *graph.Graph) (*env.Environment, error) {
	e, err := env.NewEnvironment(mapSize, agents, s.objects, pedestrianGraph, &s.graph)
	if err != nil {
		return nil, err
	}
	s.env = e
	return e, nil
}

func (s *Simulation) GetObjects() []obj.Object {
	return s.objects
}

func (s *Simulation) GetObjectByID(id int) obj.Object {
	for _, o := range s.objects {
		if o.GetId() == id {
			return o
		}
	}
	return nil
}

func (s *Simulation) GetObjectsByTag(tag obj.Tag) []obj.Object {
	res := make([]obj.Object, 0)
	for _, o := range s.objects {
		if o.GetTags().HasTag(tag) {
			res = append(res, o)
		}
	}
	return res
}

func (s *Simulation) AddObject(o obj.Object) bool {
	if o == nil || s.GetObjectByID(o.GetId()) != nil {
		return false
	}
	if o.GetId() >= s.nextObjectID {
		s.nextObjectID = o.GetId() + 1
	}
	s.objects = append(s.objects, o)
	s.SyncEnvironment()
	return true
}

func (s *Simulation) RemoveObject(id int) bool {
	idx := slices.IndexFunc(s.objects, func(o obj.Object) bool {
		return o.GetId() == id
	})
	if idx == -1 {
		return false
	}

	target := s.objects[idx]
	s.objects = slices.Delete(s.objects, idx, idx+1)

	switch v := target.(type) {
	case *obj.Road:
		if n := s.graph.GetNodeByID(v.GetInID()); n != nil {
			for _, arc := range n.GetArcs() {
				if arc.GetNextNode().GetId() == v.GetOutID() {
					s.graph.DeleteArc(arc.GetId())
					break
				}
			}
		}
	case *obj.Roundabout:
		for _, nodeID := range v.GetNodeIDs() {
			s.graph.DeleteNode(nodeID)
		}
	}

	s.CleanupOrphans()
	return true
}

// CleanupOrphans removes objects whose underlying graph nodes or arcs no longer exist.
func (s *Simulation) CleanupOrphans() {
	kept := make([]obj.Object, 0, len(s.objects))
	for _, o := range s.objects {
		if s.isObjectValid(o) {
			kept = append(kept, o)
		}
	}
	s.objects = kept
	s.cleanupTrafficLightGroups()
	s.SyncEnvironment()
}

func (s *Simulation) roadSignGraph(tags []obj.Tag) *graph.Graph {
	for _, t := range tags {
		if t.Matches(obj.TagPedestrianTrafficLight) {
			return s.pedestrianGraph
		}
	}
	return &s.graph
}

func (s *Simulation) isObjectValid(o obj.Object) bool {
	switch v := o.(type) {
	case *obj.Road:
		inNode := s.graph.GetNodeByID(v.GetInID())
		outNode := s.graph.GetNodeByID(v.GetOutID())
		return inNode != nil && outNode != nil && inNode.IsConnectedTo(v.GetOutID())
	case *obj.RoadSign:
		g := s.roadSignGraph(v.GetTags().GetTags())
		return g != nil && g.GetArcByID(v.GetArcID()) != nil
	case *obj.Roundabout:
		for _, nodeID := range v.GetNodeIDs() {
			if s.graph.GetNodeByID(nodeID) != nil {
				return true
			}
		}
		return len(v.GetNodeIDs()) == 0
	default:
		return true
	}
}

func (s *Simulation) GetRoadSignsByArc(arcID uint) []*obj.RoadSign {
	res := make([]*obj.RoadSign, 0)
	for _, o := range s.objects {
		if rs, ok := o.(*obj.RoadSign); ok && rs.GetArcID() == arcID {
			res = append(res, rs)
		}
	}
	return res
}

func (s *Simulation) Update(dt float64) {
	s.updateTrafficLightGroups(dt)
	for _, o := range s.objects {
		if s.isControlledByGroup(o.GetId()) {
			continue
		}
		if u, ok := o.(Updatable); ok {
			u.Update(dt)
		}
	}
	if s.env != nil {
		// s.env.Update() // la simu doit posseder les agents et les donner à cette fonction
	}
}

func (s *Simulation) AddNode(x int, y int, radius uint) *graph.Node {
	n := s.graph.CreateNode(x, y, radius)
	s.SyncEnvironment()
	return n
}

func (s *Simulation) AddArc(inID uint, outID uint) *graph.Arc {
	if !s.graph.AddConnection(inID, outID) {
		return nil
	}
	s.SyncEnvironment()
	if n := s.graph.GetNodeByID(inID); n != nil {
		for _, arc := range n.GetArcs() {
			if arc.GetNextNode().GetId() == outID {
				return arc
			}
		}
	}
	return nil
}

func (s *Simulation) AddPedestrianNode(x int, y int, radius uint) *graph.Node {
	if s.pedestrianGraph == nil {
		g := graph.NewGraph()
		s.pedestrianGraph = &g
	}
	return s.pedestrianGraph.CreateNode(x, y, radius)
}

func (s *Simulation) AddPedestrianArc(inID uint, outID uint) *graph.Arc {
	if s.pedestrianGraph == nil || !s.pedestrianGraph.AddConnection(inID, outID) {
		return nil
	}
	if n := s.pedestrianGraph.GetNodeByID(inID); n != nil {
		for _, arc := range n.GetArcs() {
			if arc.GetNextNode().GetId() == outID {
				return arc
			}
		}
	}
	return nil
}

func (s *Simulation) AddRoad(inID uint, outID uint) *obj.Road {
	if !s.graph.AddConnection(inID, outID) {
		return nil
	}
	n1 := s.graph.GetNodeByID(inID)
	n2 := s.graph.GetNodeByID(outID)
	mid := n1.GetPose().Add(n2.GetPose()).Scale(0.5)

	road := obj.NewRoad(s.nextObjectID, mid, inID, outID)
	s.nextObjectID++
	s.objects = append(s.objects, road)
	s.SyncEnvironment()
	return road
}

func (s *Simulation) AddRoundabout(schema []byte, pos graph.Vec2f) (*obj.Roundabout, error) {
	var data graph.GraphData
	if err := json.Unmarshal(schema, &data); err != nil {
		return nil, err
	}

	inIDs, outIDs, nodeIDs := s.graph.AddSubGraph(data, pos)
	rb := obj.NewRoundabout(s.nextObjectID, pos, inIDs, outIDs, nodeIDs, schema)
	s.nextObjectID++
	s.objects = append(s.objects, rb)
	s.SyncEnvironment()
	return rb, nil
}

// AddRoundaboutFromFile charge un rond-point depuis un fichier JSON et l'ajoute à la simulation.
func (s *Simulation) AddRoundaboutFromFile(path string, pos graph.Vec2f) (*obj.Roundabout, error) {
	schema, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return s.AddRoundabout(schema, pos)
}

// AddDefaultRoundabout ajoute le rond-point 4 voies par défaut pour simplifier l'appel depuis la GUI.
func (s *Simulation) AddDefaultRoundabout(pos graph.Vec2f) (*obj.Roundabout, error) {
	return s.AddRoundaboutFromFile(DefaultRoundaboutPath, pos)
}

func (s *Simulation) AddWall(pos graph.Vec2f, width float32, height float32) *obj.Wall {
	wall := obj.NewWall(s.nextObjectID, pos, width, height)
	s.nextObjectID++
	s.objects = append(s.objects, wall)
	s.SyncEnvironment()
	return wall
}

func (s *Simulation) AddRoadSign(pos graph.Vec2f, arcID uint, tags ...obj.Tag) *obj.RoadSign {
	g := s.roadSignGraph(tags)
	if g == nil || g.GetArcByID(arcID) == nil {
		return nil
	}
	rs := obj.NewRoadSign(s.nextObjectID, pos, arcID, tags...)
	s.nextObjectID++
	s.objects = append(s.objects, rs)
	s.SyncEnvironment()
	return rs
}

func (s *Simulation) PlaceRoadSignNear(pos graph.Vec2f, maxDist float32, tags ...obj.Tag) *obj.RoadSign {
	g := s.roadSignGraph(tags)
	if g == nil {
		return nil
	}
	arc := g.IsThereArc(pos.GetX(), pos.GetY(), maxDist)
	if arc == nil {
		return nil
	}
	return s.AddRoadSign(pos, arc.GetId(), tags...)
}

func (s *Simulation) MoveObject(id int, newPos graph.Vec2f) bool {
	target := s.GetObjectByID(id)
	if target == nil {
		return false
	}
	if rb, ok := target.(*obj.Roundabout); ok {
		return s.MoveRoundabout(rb, newPos)
	}
	if movable, ok := target.(interface{ SetPos(graph.Vec2f) }); ok {
		movable.SetPos(newPos)
		s.SyncEnvironment()
		return true
	}
	return false
}

func (s *Simulation) findClosestNodeID(ids []uint, pos graph.Vec2f) (uint, bool) {
	var bestID uint
	var bestDist float32
	found := false

	for _, id := range ids {
		n := s.graph.GetNodeByID(id)
		if n == nil {
			continue
		}
		dist := n.GetPose().GetDistanceWith(pos)
		if !found || dist < bestDist {
			bestID = id
			bestDist = dist
			found = true
		}
	}
	return bestID, found
}

func (s *Simulation) FindClosestRoundaboutIn(rb *obj.Roundabout, pos graph.Vec2f) (uint, bool) {
	if rb == nil {
		return 0, false
	}
	return s.findClosestNodeID(rb.GetInIDs(), pos)
}

func (s *Simulation) FindClosestRoundaboutOut(rb *obj.Roundabout, pos graph.Vec2f) (uint, bool) {
	if rb == nil {
		return 0, false
	}
	return s.findClosestNodeID(rb.GetOutIDs(), pos)
}

func (s *Simulation) ConnectToRoundabout(fromNodeID uint, rb *obj.Roundabout) *obj.Road {
	fromNode := s.graph.GetNodeByID(fromNodeID)
	if fromNode == nil || rb == nil {
		return nil
	}
	inID, ok := s.FindClosestRoundaboutIn(rb, fromNode.GetPose())
	if !ok {
		return nil
	}
	return s.AddRoad(fromNodeID, inID)
}

func (s *Simulation) ConnectFromRoundabout(rb *obj.Roundabout, toNodeID uint) *obj.Road {
	toNode := s.graph.GetNodeByID(toNodeID)
	if toNode == nil || rb == nil {
		return nil
	}
	outID, ok := s.FindClosestRoundaboutOut(rb, toNode.GetPose())
	if !ok {
		return nil
	}
	return s.AddRoad(outID, toNodeID)
}

func (s *Simulation) MoveRoundabout(rb *obj.Roundabout, newPos graph.Vec2f) bool {
	if rb == nil {
		return false
	}
	delta := newPos.Sub(rb.GetPos())
	for _, nodeID := range rb.GetNodeIDs() {
		if n := s.graph.GetNodeByID(nodeID); n != nil {
			n.SetPos(n.GetPose().Add(delta))
		}
	}
	rb.SetPos(newPos)
	s.SyncEnvironment()
	return true
}

func nodesToSlice(g *graph.Graph) []*graph.Node {
	if g == nil {
		return nil
	}
	nodes := make([]*graph.Node, 0, len(g.GetNodes()))
	for _, n := range g.GetNodes() {
		nodes = append(nodes, n)
	}
	return nodes
}

func poiNodes(g *graph.Graph) []*graph.Node {
	if g == nil {
		return nil
	}
	var pois []*graph.Node
	for _, n := range g.GetNodes() {
		if n.HasTag("POI") {
			pois = append(pois, n)
		}
	}
	if len(pois) >= 2 {
		return pois
	}
	return nodesToSlice(g)
}

func pickStartAndGoal(nodes []*graph.Node) (*graph.Node, *graph.Node) {
	if len(nodes) == 0 {
		return nil, nil
	}
	start := nodes[rand.IntN(len(nodes))]
	if len(nodes) == 1 {
		return start, start
	}
	goal := nodes[rand.IntN(len(nodes))]
	for goal.GetId() == start.GetId() {
		goal = nodes[rand.IntN(len(nodes))]
	}
	return start, goal
}

// InitAgents crée les voitures et piétons sur leurs graphes respectifs,
// avec une position de départ et un but (l'itinéraire est géré par Deliberate).
// Si au moins 2 nœuds ont le tag "POI", départ et but sont choisis parmi eux.
func (s *Simulation) InitAgents(nbCars int, nbPedestrians int, envChan chan com.EnvRequest) {
	carNodes := poiNodes(&s.graph)
	minCarFov := utils.NewFieldOfVision(40, 20*math.Pi/180)
	maxCarFov := utils.NewFieldOfVision(60, 25*math.Pi/180)

	for i := 0; i < nbCars; i++ {
		if len(carNodes) == 0 {
			break
		}
		start, goal := pickStartAndGoal(carNodes)
		inbox := make(chan com.Order)
		outbox := make(chan com.Report)
		car := agt.NewCar(s.nextAgentID, start.GetPose(), 20, 1, 3, 1, minCarFov, maxCarFov, inbox, envChan)
		s.nextAgentID++
		car.SetGoal(goal)
		s.agents = append(s.agents, car)
		s.agentInboxes = append(s.agentInboxes, inbox)
		s.agentOutboxes = append(s.agentOutboxes, outbox)
		if envChan != nil {
			go car.Start()
		}
	}

	pedNodes := poiNodes(s.pedestrianGraph)
	minPedFov := utils.NewFieldOfVision(30, 15*math.Pi/180)
	maxPedFov := utils.NewFieldOfVision(60, 35*math.Pi/180)

	for i := 0; i < nbPedestrians; i++ {
		if len(pedNodes) == 0 {
			break
		}
		start, goal := pickStartAndGoal(pedNodes)
		inbox := make(chan com.Order)
		outbox := make(chan com.Report)
		ped := agt.NewPedestrian(s.nextAgentID, start.GetPose(), 10, 1, 3, 1, minPedFov, maxPedFov, inbox, envChan)
		s.nextAgentID++
		ped.SetGoal(goal)
		s.agents = append(s.agents, ped)
		s.agentInboxes = append(s.agentInboxes, inbox)
		s.agentOutboxes = append(s.agentOutboxes, outbox)
		if envChan != nil {
			go ped.Start()
		}
	}

	s.SyncEnvironment()
}

// ComputeDeltaTime renvoie le temps écoulé (en secondes) depuis le dernier tick.
func (s *Simulation) ComputeDeltaTime() float64 {
	now := time.Now()
	if s.lastTick.IsZero() {
		s.lastTick = now
		return 1.0 / 30.0
	}
	dt := now.Sub(s.lastTick).Seconds()
	s.lastTick = now
	if dt > 0.1 {
		dt = 0.1
	}
	return dt
}

// Step exécute un pas de simulation avec le delta time dt.
func (s *Simulation) Step(dt float64) {
	s.Update(dt)
	for i, inbox := range s.agentInboxes {
		inbox <- com.NewOrder(com.Play, s.agentOutboxes[i])
	}
	for _, outbox := range s.agentOutboxes {
		<-outbox
	}
	if s.env != nil {
		s.env.Update(s.agents)
	}
}

func (s *Simulation) IsRunning() bool {
	return s.running
}

// Start lance la boucle de simulation dans une goroutine avec un ticker à `fps` images/seconde.
func (s *Simulation) Start(fps int) {
	if s.running {
		return
	}
	if fps <= 0 {
		fps = 30
	}
	s.running = true
	s.lastTick = time.Now()
	s.stopChan = make(chan struct{})
	interval := time.Second / time.Duration(fps)

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-s.stopChan:
				return
			case <-ticker.C:
				dt := s.ComputeDeltaTime()
				s.Step(dt)
			}
		}
	}()
}

// Stop arrête la boucle de simulation.
func (s *Simulation) Stop() {
	if !s.running {
		return
	}
	s.running = false
	close(s.stopChan)
}

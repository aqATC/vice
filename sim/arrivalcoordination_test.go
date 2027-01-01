package sim

import (
	"testing"

	av "github.com/mmp/vice/aviation"
	"github.com/mmp/vice/aviation/db"
)

func TestArrivalSpeedCoordinationScope(t *testing.T) {
	s := &Sim{
		State: &CommonState{
			DynamicState: DynamicState{
				CurrentConsolidation: map[TCW]*TCPConsolidation{"4A": {PrimaryTCP: "4A"}},
			},
			StaticState: StaticState{ArrivalAirports: map[av.ICAOAirportCode]any{"KEWR": true}},
		},
		ControlPositions:             map[TCP]*av.Controller{"4P": {}, "4A": {}, "4W": {}},
		VirtualControllers:           []TCP{"4P", "4W"},
		ScenarioDefaultConsolidation: PositionConsolidation{"4A": nil},
	}
	if err := s.SetArrivalSpeedRequest("4A", "4P", "4A", "KEWR", 210); err != nil {
		t.Fatal(err)
	}
	makeArrival := func() *Aircraft {
		ac := MakeTestAircraft("UAL123", "4R")
		ac.ArrivalAirport = "KEWR"
		ac.FlightRules = av.FlightRulesIFR
		ac.ControllerFrequency = "4P"
		ac.FlightPlan = &FlightPlan{TypeOfFlight: av.FlightTypeArrival, Rules: av.FlightRulesIFR,
			TrackingController: "4P", InboundHandoffController: "4A"}
		return ac
	}
	ac := makeArrival()
	r, ok := s.arrivalSpeedRequestFor(ac)
	if !ok || r.Speed != 210 {
		t.Fatalf("matching arrival: %v %v", r, ok)
	}
	ac.ArrivalSpeedRequestID = r.ID
	if _, ok := s.arrivalSpeedRequestFor(ac); ok {
		t.Fatal("reissued the same request")
	}
	for _, tc := range []struct {
		name   string
		change func(*Aircraft)
	}{
		{"other airport", func(ac *Aircraft) { ac.ArrivalAirport = "KJFK" }},
		{"other receiving sector", func(ac *Aircraft) { ac.FlightPlan.InboundHandoffController = "4W" }},
		{"other feeder", func(ac *Aircraft) { ac.ControllerFrequency = "4W"; ac.FlightPlan.TrackingController = "4W" }},
		{"already handed off", func(ac *Aircraft) { ac.FlightPlan.TrackingController = "4A" }},
		{"other frequency", func(ac *Aircraft) { ac.ControllerFrequency = "4A" }},
		{"departure", func(ac *Aircraft) { ac.FlightPlan.TypeOfFlight = av.FlightTypeDeparture }},
		{"overflight", func(ac *Aircraft) { ac.FlightPlan.TypeOfFlight = av.FlightTypeOverflight }},
		{"VFR", func(ac *Aircraft) { ac.FlightRules = av.FlightRulesVFR; ac.FlightPlan.Rules = av.FlightRulesVFR }},
		{"cleared", func(ac *Aircraft) { ac.Nav.Approach.Cleared = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ac := makeArrival()
			tc.change(ac)
			if _, ok := s.arrivalSpeedRequestFor(ac); ok {
				t.Fatal("unrelated aircraft matched")
			}
		})
	}
	if err := s.SetArrivalSpeedRequest("4A", "4P", "4A", "KEWR", 0); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.arrivalSpeedRequestFor(makeArrival()); ok {
		t.Fatal("cancelled request still applies")
	}
	if err := s.SetArrivalSpeedRequest("4A", "4P", "4W", "KEWR", 210); err == nil {
		t.Fatal("accepted request for unowned receiving sector")
	}
}

func TestVFRFlightFollowingOverflightHandoff(t *testing.T) {
	s := newReadyInboundTestSim()
	s.InboundAssignments = map[string]TCP{"TEST": "2A"}
	ac := testInboundAircraft("N123AB", "C172", av.FlightTypeOverflight, [2]float32{-73, 41})
	ac.FlightRules = av.FlightRulesVFR
	ac.CruiseAltitude = 5500
	ac.DepartureAirport = "KABE"
	ac.ArrivalAirport = "KHPN"
	of := &av.Overflight{InitialController: "14", TypeOfFlight: av.FlightTypeOverflight, FlightRulesString: "VFR"}
	if err := s.finalizeOverflight(ac, of, "TEST"); err != nil {
		t.Fatal(err)
	}
	if ac.FlightPlan == nil || ac.FlightPlan.Rules != av.FlightRulesVFR ||
		ac.FlightPlan.TypeOfFlight != av.FlightTypeOverflight ||
		ac.FlightPlan.AssignedSquawk != ac.Squawk || ac.Squawk == 0o1200 ||
		ac.ControllerFrequency != "14" {
		t.Fatalf("incorrect tracked VFR flight: %+v", ac.FlightPlan)
	}
	s.Aircraft[ac.ADSBCallsign] = ac
	s.applyWaypointActionEvent(ac, av.WaypointActionEvent{Actions: av.WaypointActions{HumanHandoff: true}})
	if ac.FlightPlan.HandoffController != "2A" {
		t.Fatalf("VFR handoff destination: %s", ac.FlightPlan.HandoffController)
	}
}

func TestArrivalSpeedCoordinationIssuesCap(t *testing.T) {
	s := newReadyInboundTestSim()
	s.VirtualControllers = []TCP{"14"}
	s.State.ArrivalAirports = map[av.ICAOAirportCode]any{"KJFK": true}
	if err := s.SetArrivalSpeedRequest("A", "14", "2A", "KJFK", 210); err != nil {
		t.Fatal(err)
	}
	ac := testInboundAircraft("DAL1", "B738", av.FlightTypeArrival, [2]float32{-73, 41})
	ac.Nav.Perf = db.DB.AircraftPerformance["B738"]
	ac.ControllerFrequency = "14"
	ac.FlightPlan = &FlightPlan{TypeOfFlight: av.FlightTypeArrival, Rules: av.FlightRulesIFR,
		TrackingController: "14", InboundHandoffController: "2A"}
	s.checkArrivalSpeedRequest(ac)
	if sr := ac.Nav.Speed.Assigned; sr == nil || sr.Range[1] != 210 || sr.Range[0] != 0 {
		t.Fatalf("expected a 210-knot cap, got %v", sr)
	}
	ac.FlightPlan.TrackingController = "2A"
	ac.ControllerFrequency = "2A"
	slower := av.MakeAtSpeedRestriction(180)
	ac.Nav.Speed.Assigned = &slower
	s.checkArrivalSpeedRequest(ac)
	if ac.Nav.Speed.Assigned != &slower {
		t.Fatal("coordination interfered after handoff")
	}
}

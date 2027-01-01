package sim

import (
	"testing"

	av "github.com/mmp/vice/aviation"
	"github.com/mmp/vice/math"
)

func TestApproachCaptureWaitsForOwnershipContactAndArea(t *testing.T) {
	s := &Sim{
		State:            &CommonState{},
		ControlPositions: map[TCP]*av.Controller{"4P": {}, "4A": {}},
		ApproachCaptures: []ApproachCaptureArea{
			{Controller: "4P", Airport: "KEWR", Approach: "I4R", EntryFix: "VFIX",
				RadiusNM: 20, center: math.Point2LL{0, 0}},
		},
	}
	ac := MakeTestAircraft("AAL123", "4R")
	ac.ArrivalAirport = "KEWR"
	ac.ControllerFrequency = "4A"
	ac.FlightPlan = &FlightPlan{TrackingController: "4P", Rules: av.FlightRulesIFR}
	heading := math.MagneticHeading(190)
	ac.Nav.Heading.Assigned = &heading
	entry := av.Waypoint{Fix: "VFIX", Location: math.Point2LL{0, 0.05}}
	entry.SetIAF(true)
	ac.Nav.Approach.Assigned.Waypoints = []av.WaypointArray{
		{entry, {Fix: "NEXT", Location: math.Point2LL{0, 0.01}}},
	}
	s.checkApproachCapture(ac)
	if ac.Nav.DeferredNavHeading != nil {
		t.Fatal("handoff alone issued instructions")
	}
	ac.ControllerFrequency = "4P"
	s.checkApproachCapture(ac)
	if ac.Nav.DeferredNavHeading != nil {
		t.Fatal("frequency alone issued instructions before check-in")
	}
	ac.ApproachCaptureReady = true
	ac.FlightPlan.TrackingController = "4A"
	s.checkApproachCapture(ac)
	if ac.Nav.DeferredNavHeading != nil || !ac.ApproachCaptureReady {
		t.Fatal("capture must wait for track ownership")
	}
	ac.FlightPlan.TrackingController = "4P"
	ac.Nav.FlightState.Position = math.Point2LL{0, 1}
	s.checkApproachCapture(ac)
	if ac.Nav.DeferredNavHeading != nil || !ac.ApproachCaptureReady {
		t.Fatal("outside capture circle, must keep waiting")
	}
	ac.Nav.FlightState.Position = math.Point2LL{0, 5.0 / 60}
	s.checkApproachCapture(ac)
	wps := ac.Nav.AssignedWaypoints()
	if len(wps) < 2 || wps[0].Fix != "VFIX" || wps[1].Fix != "NEXT" {
		t.Fatalf("expected direct to approach entry and onward route, got %v", wps)
	}
	if ac.ApproachCaptureReady || !ac.Nav.Approach.Cleared {
		t.Fatal("must clear approach and consume capture")
	}
	dh := ac.Nav.DeferredNavHeading
	s.checkApproachCapture(ac)
	if ac.Nav.DeferredNavHeading != dh {
		t.Fatal("must not reissue on next tick")
	}
}

func TestApproachCapturePolygon(t *testing.T) {
	c := ApproachCaptureArea{
		polygon: []math.Point2LL{{0, 0}, {1, 0}, {1, 1}, {0, 1}},
	}
	if !c.contains(math.Point2LL{0.5, 0.5}) || c.contains(math.Point2LL{1.5, 0.5}) {
		t.Fatal("incorrect polygon containment")
	}
}

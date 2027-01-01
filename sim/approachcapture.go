// sim/approachcapture.go
// Copyright(c) vice contributors, licensed under the GNU Public License, Version 3.
// SPDX-License-Identifier: GPL-3.0-only

package sim

import (
	av "github.com/mmp/vice/aviation"
	"github.com/mmp/vice/math"
	"github.com/mmp/vice/nav"
	"github.com/mmp/vice/speech"
	"github.com/mmp/vice/util"
)

// ApproachCaptureArea is an opt-in, scenario-specific virtual controller instruction.
// Geometry is independent of the aircraft's route and is resolved at scenario load.
type ApproachCaptureArea struct {
	Controller TCP                `json:"controller"`
	Airport    av.ICAOAirportCode `json:"airport"`
	Approach   string             `json:"approach"`
	EntryFix   string             `json:"entry_fix"`
	Center     string             `json:"center,omitempty"`
	RadiusNM   float32            `json:"radius_nm,omitempty"`
	Polygon    []string           `json:"polygon,omitempty"`
	Altitude   int                `json:"altitude,omitempty"`
	Speed      int                `json:"speed,omitempty"`

	center  math.Point2LL
	polygon []math.Point2LL
}

func (c *ApproachCaptureArea) contains(p math.Point2LL) bool {
	if len(c.polygon) >= 3 {
		return math.PointInPolygon2LL(p, c.polygon)
	}
	return c.RadiusNM > 0 && math.NMDistance2LL(p, c.center) <= c.RadiusNM
}

func captureEntryValid(ap *av.Approach, fix string) bool {
	if ap == nil || fix == "" || ap.Type == av.VisualApproach ||
		ap.Type == av.ChartedVisualApproach || ap.Type == av.UnknownApproach {
		return false
	}
	for _, route := range ap.Waypoints {
		for _, wp := range route {
			if wp.Fix == fix && (wp.IAF() || wp.IF()) {
				return true
			}
		}
	}
	return false
}

func (c *ApproachCaptureArea) Validate(airports map[av.ICAOAirportCode]*av.Airport,
	positions map[TCP]*av.Controller, consolidation PositionConsolidation,
	locate func(string) (math.Point2LL, bool), e *util.ErrorLogger) {
	if !isVirtualPosition(positions, consolidation, c.Controller) {
		e.ErrorString("controller %q must be a virtual controller", c.Controller)
	}
	if ap := airports[c.Airport]; ap == nil {
		e.ErrorString("unknown capture airport %q", c.Airport)
	} else if !captureEntryValid(ap.Approaches[c.Approach], c.EntryFix) {
		e.ErrorString("approach %q must contain entry fix %q marked IAF or IF", c.Approach, c.EntryFix)
	}

	if len(c.Polygon) > 0 {
		if c.Center != "" || c.RadiusNM != 0 || len(c.Polygon) < 3 {
			e.ErrorString("use either a polygon of at least three points or center and radius_nm")
		}
		c.polygon = nil
		for _, point := range c.Polygon {
			if p, ok := locate(point); ok {
				c.polygon = append(c.polygon, p)
			} else {
				e.ErrorString("unknown capture polygon point %q", point)
			}
		}
	} else if c.Center == "" || c.RadiusNM <= 0 || c.RadiusNM > 200 {
		e.ErrorString("capture circle requires center and radius_nm between 0 and 200")
	} else if p, ok := locate(c.Center); ok {
		c.center = p
	} else {
		e.ErrorString("unknown capture center %q", c.Center)
	}

	if c.Altitude < 0 || c.Altitude > 60000 || c.Speed < 0 || c.Speed > 600 {
		e.ErrorString("invalid capture altitude or speed")
	}
}

// checkApproachCapture runs once per simulation update, not upon passing a waypoint.
// Only aircraft checked in with a virtual controller are eligible.
func (s *Sim) checkApproachCapture(ac *Aircraft) {
	if !ac.ApproachCaptureReady || len(s.ApproachCaptures) == 0 {
		return
	}
	if !s.isVirtualController(ac.ControllerFrequency) {
		ac.ApproachCaptureReady = false
		return
	}
	if ac.FlightPlan == nil || ac.FlightPlan.TrackingController != ac.ControllerFrequency ||
		ac.FlightPlan.HandoffController != "" || ac.FlightPlan.Rules != av.FlightRulesIFR ||
		ac.Nav.FlightState.Progress != nav.PhaseArrival || ac.Instructions.WentAround ||
		ac.Nav.Approach.EffectivelyCleared() || ac.Nav.Heading.Hold != nil {
		return
	}
	if _, onHeading := ac.Nav.AssignedHeading(); !onHeading {
		return
	}
	for _, c := range s.ApproachCaptures {
		if c.Controller != ac.ControllerFrequency || c.Airport != ac.ArrivalAirport ||
			c.Approach != ac.Nav.Approach.AssignedId ||
			!captureEntryValid(ac.Nav.Approach.Assigned, c.EntryFix) || !c.contains(ac.Position()) {
			continue
		}
		// Consume once per check-in, including on refusal, to avoid repeated instructions.
		ac.ApproachCaptureReady = false
		defer ac.commandsFrom(string(c.Controller), false)()
		now := s.State.SimTime
		if _, ok := ac.DirectFix(c.EntryFix, av.TurnClosest, now, 0).(speech.NavigationIntent); !ok {
			return
		}
		if c.Altitude > 0 {
			ac.AssignAltitude(c.Altitude, false, now, 0)
		}
		// DirectFix schedules a route; ClearedApproach sees that assigned route
		// immediately and joins the approach at its first matching fix.
		if _, refused := ac.ClearedApproach(c.Approach, now, 0, nil).(speech.Refusal); refused {
			return
		}
		if c.Speed > 0 {
			sr := av.MakeAtSpeedRestriction(float32(c.Speed))
			ac.AssignSpeed(&sr, false, s.temperatureAt(ac))
		}
		return
	}
}

// sim/arrivalcoordination.go
// SPDX-License-Identifier: GPL-3.0-only

package sim

import (
	"fmt"
	"slices"

	av "github.com/mmp/vice/aviation"
	"github.com/mmp/vice/nav"
)

// ArrivalSpeedRequest coordinates a maximum indicated speed for a specific
// virtual feeder, receiving position and destination. Zero cancels a request.
type ArrivalSpeedRequest struct {
	Feeder   TCP
	Receiver TCP
	Airport  av.ICAOAirportCode
	Speed    int
	ID       uint64
}

func (s *Sim) SetArrivalSpeedRequest(tcw TCW, feeder, receiver TCP, airport av.ICAOAirportCode, speed int) error {
	if !s.State.TCWControlsPosition(tcw, receiver) {
		return fmt.Errorf("you do not control %s", receiver)
	}
	if !s.isVirtualController(feeder) || !slices.Contains(s.VirtualControllers, feeder) {
		return fmt.Errorf("%s is not a virtual controller in this scenario", feeder)
	}
	if _, ok := s.State.ArrivalAirports[airport]; !ok {
		return fmt.Errorf("%s is not an arrival airport in this scenario", airport)
	}
	if speed != 0 && (speed < 120 || speed > 250 || speed%10 != 0) {
		return fmt.Errorf("speed must be 120–250 knots in 10-knot increments")
	}
	s.State.ArrivalSpeedRequests = slices.DeleteFunc(s.State.ArrivalSpeedRequests, func(r ArrivalSpeedRequest) bool {
		return r.Feeder == feeder && r.Receiver == receiver && r.Airport == airport
	})
	if speed != 0 {
		s.State.NextArrivalSpeedRequestID++
		s.State.ArrivalSpeedRequests = append(s.State.ArrivalSpeedRequests, ArrivalSpeedRequest{
			Feeder: feeder, Receiver: receiver, Airport: airport, Speed: speed, ID: s.State.NextArrivalSpeedRequestID,
		})
	}
	s.publish()
	return nil
}

// arrivalSpeedRequestFor requires the feeder to own both radar and radio;
// a handed-off aircraft or traffic for another sector must not be changed.
func (s *Sim) arrivalSpeedRequestFor(ac *Aircraft) (ArrivalSpeedRequest, bool) {
	fp := ac.FlightPlan
	if fp == nil || fp.TypeOfFlight != av.FlightTypeArrival || fp.Rules != av.FlightRulesIFR ||
		ac.FlightRules != av.FlightRulesIFR || ac.Phase() != nav.PhaseArrival ||
		ac.Nav.Approach.EffectivelyCleared() || ac.Nav.Heading.Hold != nil ||
		fp.TrackingController != ac.ControllerFrequency || !s.isVirtualController(ac.ControllerFrequency) {
		return ArrivalSpeedRequest{}, false
	}
	dest := fp.InboundHandoffController
	if fp.HandoffController != "" {
		dest = fp.HandoffController
	}
	for _, r := range s.State.ArrivalSpeedRequests {
		if r.Feeder == ac.ControllerFrequency && r.Receiver == dest && r.Airport == ac.ArrivalAirport &&
			r.ID != ac.ArrivalSpeedRequestID {
			return r, true
		}
	}
	return ArrivalSpeedRequest{}, false
}

func (s *Sim) checkArrivalSpeedRequest(ac *Aircraft) {
	r, ok := s.arrivalSpeedRequestFor(ac)
	if !ok {
		return
	}
	// Do not loosen a slower existing controller or published restriction.
	for _, sr := range []*av.SpeedRestriction{ac.Nav.Speed.Assigned, ac.Nav.Speed.Restriction} {
		if sr != nil && !sr.IsMach && sr.Range[1] <= float32(r.Speed) {
			return
		}
	}
	// Use a cap, not an exact speed: aircraft already flying slower should
	// not speed up. A refusal is not retried every sim second.
	ac.ArrivalSpeedRequestID = r.ID
	defer ac.commandsFrom(string(r.Feeder), false)()
	sr := av.MakeAtOrBelowSpeedRestriction(float32(r.Speed))
	ac.AssignSpeed(&sr, false, s.temperatureAt(ac))
}

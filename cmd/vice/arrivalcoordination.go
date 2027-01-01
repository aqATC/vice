// cmd/vice/arrivalcoordination.go
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"slices"

	"github.com/AllenDang/cimgui-go/imgui"
	av "github.com/mmp/vice/aviation"
	"github.com/mmp/vice/client"
	"github.com/mmp/vice/platform"
	"github.com/mmp/vice/sim"
	"github.com/mmp/vice/util"
)

var arrivalCoordinationUI struct {
	feeder   sim.TCP
	receiver sim.TCP
	airport  av.ICAOAirportCode
	speed    int32
	status   string
}

func coordinationCombo[T ~string](label string, choice *T, options []T) {
	if !slices.Contains(options, *choice) {
		*choice = ""
		if len(options) > 0 {
			*choice = options[0]
		}
	}
	imgui.SetNextItemWidth(180)
	if imgui.BeginCombo(label, string(*choice)) {
		for _, option := range options {
			if imgui.SelectableBoolV(string(option), option == *choice, 0, imgui.Vec2{}) {
				*choice = option
			}
		}
		imgui.EndCombo()
	}
}

func drawArrivalCoordinationWindow(c *client.ControlClient, config *Config, p platform.Platform) {
	applyPinWindowClass("Arrival Coordination", config, p)
	imgui.BeginV("Arrival Coordination", &ui.showArrivalCoordination, imgui.WindowFlagsAlwaysAutoResize)
	defer imgui.End()
	drawPinButton("Arrival Coordination", config.UnpinnedWindows, p)

	f := &arrivalCoordinationUI
	if f.speed == 0 {
		f.speed = 210
	}
	feeders := slices.Clone(c.State.CoordinationFeeders)
	slices.Sort(feeders)
	feeders = slices.Compact(feeders)
	receivers := c.State.GetPositionsForTCW(c.State.UserTCW)
	airports := util.SortedMapKeys(c.State.ArrivalAirports)

	coordinationCombo("Virtual feeder", &f.feeder, feeders)
	coordinationCombo("Receiving sector", &f.receiver, receivers)
	coordinationCombo("Arrival airport", &f.airport, airports)
	imgui.SetNextItemWidth(120)
	imgui.InputIntV("Maximum speed (KIAS)", &f.speed, 10, 20, 0)
	valid := f.feeder != "" && f.receiver != "" && f.airport != "" &&
		f.speed >= 120 && f.speed <= 250 && f.speed%10 == 0
	if !valid {
		imgui.BeginDisabled()
	}
	if imgui.Button("Request speed") {
		f.status = "Sending request..."
		c.SetArrivalSpeedRequest(f.feeder, f.receiver, f.airport, int(f.speed), func(err error) {
			if err != nil {
				f.status = err.Error()
			} else {
				f.status = "Request acknowledged"
			}
		})
	}
	if !valid {
		imgui.EndDisabled()
	}
	if f.status != "" {
		imgui.TextUnformatted(f.status)
	}
	imgui.Separator()
	imgui.Text("Active requests")
	for _, r := range c.State.ArrivalSpeedRequests {
		if !c.State.TCWControlsPosition(c.State.UserTCW, r.Receiver) {
			continue
		}
		imgui.Text(fmt.Sprintf("%s > %s  %s  %d kt or less", r.Feeder, r.Receiver, r.Airport, r.Speed))
		imgui.SameLine()
		if imgui.Button(fmt.Sprintf("Cancel##%d", r.ID)) {
			c.SetArrivalSpeedRequest(r.Feeder, r.Receiver, r.Airport, 0, func(err error) {
				if err != nil {
					f.status = err.Error()
				} else {
					f.status = "Request cancelled; existing aircraft keep their last clearance"
				}
			})
		}
	}
	imgui.TextWrapped("Applies to IFR arrivals while the feeder has radar and communications. Cancelling stops new instructions; existing aircraft retain their last clearance.")
}

package battery

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"uberlauncher/internal/entry"
	"uberlauncher/internal/skill"
)

const (
	fullChargeLimit   = 100
	preservationLimit = 80
)

type BatterySkill struct {
	ctx skill.Context
}

func New() skill.Skill {
	return &BatterySkill{}
}

func (s *BatterySkill) Id() string { return "battery" }

func (s *BatterySkill) Init(ctx skill.Context) {
	s.ctx = ctx

	ctx.Status.Register("battery:icon", 60*time.Second, batteryIcon)
	ctx.Status.Register("battery:percentage", 60*time.Second, batteryPercentage)

	if !hasChargeLimit() {
		return
	}

	if !ctx.Runtime.HasCommand("pkexec") {
		ctx.Notifier.ReportError(errors.New("pkexec not found"))
		return
	}

	ctx.Store.UpsertEntry(entry.Entry{
		Label: "battery full charge",
		Run: func(ec entry.Context) {
			s.setChargeLimit(fullChargeLimit, ec)
		},
	})
	ctx.Store.UpsertEntry(entry.Entry{
		Label: "battery preservation",
		Run: func(ec entry.Context) {
			s.setChargeLimit(preservationLimit, ec)
		},
	})
}

func (s *BatterySkill) setChargeLimit(limit int, ec entry.Context) {
	base := batteryBase()
	if base == "" {
		s.ctx.Notifier.ReportError(errors.New("no battery found"))
		ec.UI.KeepOpen()
		return
	}

	cmd := s.ctx.Runtime.Command("pkexec", "tee", filepath.Join(base, "charge_control_end_threshold"))
	cmd.Stdin = strings.NewReader(strconv.Itoa(limit))
	if err := cmd.Run(); err != nil {
		s.ctx.Notifier.ReportError(err)
		ec.UI.KeepOpen()
	}
}

// hasChargeLimit reports whether the battery driver lets us set a charge limit.
// Many laptops expose a battery without this attribute.
func hasChargeLimit() bool {
	base := batteryBase()
	if base == "" {
		return false
	}

	_, err := os.Stat(filepath.Join(base, "charge_control_end_threshold"))
	return err == nil
}

func batteryBase() string {
	paths, _ := filepath.Glob("/sys/class/power_supply/BAT*/capacity")
	if len(paths) == 0 {
		return ""
	}
	return filepath.Dir(paths[0])
}

func batteryIcon() string {
	base := batteryBase()
	if base == "" {
		return ""
	}

	capacityData, err := os.ReadFile(filepath.Join(base, "capacity"))
	if err != nil {
		return ""
	}
	capacity, err := strconv.Atoi(strings.TrimSpace(string(capacityData)))
	if err != nil {
		return ""
	}

	statusData, _ := os.ReadFile(filepath.Join(base, "status"))
	if strings.TrimSpace(string(statusData)) == "Charging" || strings.TrimSpace(string(statusData)) == "Full" {
		return "󰂇"
	}

	icons := []string{"󰁺", "󰁻", "󰁼", "󰁽", "󰁾", "󰁿", "󰂀", "󰂁", "󰂂", "󰁹"}
	return icons[min(capacity/10, len(icons)-1)]
}

func batteryPercentage() string {
	base := batteryBase()
	if base == "" {
		return ""
	}

	data, err := os.ReadFile(filepath.Join(base, "capacity"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

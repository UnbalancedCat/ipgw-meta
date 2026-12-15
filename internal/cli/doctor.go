package cli

import (
	"context"
	"fmt"

	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/diagnostics"
)

func (r commandRuntime) runDoctor(ctx context.Context, args []string) int {
	const command = "doctor"
	probe := false
	for _, arg := range args {
		switch arg {
		case "--probe":
			if probe {
				return r.render.failure(command, invalidArgument(fmt.Errorf("--probe was specified more than once")))
			}
			probe = true
		default:
			return r.render.failure(command, invalidArgument(fmt.Errorf("unknown doctor argument")))
		}
	}
	report, err := diagnostics.Doctor(ctx, r.gateway, diagnostics.DoctorOptions{
		Store: r.store, BaseDir: r.providerOptions.BaseDir, Version: r.version, Probe: probe,
		Request: app.RequestOptions{Profile: r.profile, BindIP: r.bindIP},
	}, nil)
	if err != nil && len(report.Checks) == 0 {
		return r.render.failure(command, err)
	}

	if r.render.mode == outputHuman {
		p := r.palette()
		rows := make([][]string, 0, len(report.Checks))
		for _, chk := range report.Checks {
			st := chk.Status
			switch chk.Status {
			case "pass":
				st = p.green("PASS")
			case "warn":
				st = p.yellow("WARN")
			case "fail":
				st = p.red("FAIL")
			}
			rows = append(rows, []string{st, chk.ID, chk.Summary})
		}
		r.printBanner()
		renderTable(r.render.out, p, []string{"STATUS", "CHECK", "SUMMARY"}, rows, nil)
	}

	if err != nil {
		return r.render.failureWithDetails(command, err, wireErrorDetails{Doctor: &report})
	}
	return r.render.success(command, report)
}

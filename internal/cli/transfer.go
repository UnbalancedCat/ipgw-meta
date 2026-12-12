package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

func (r commandRuntime) exportProfiles(ctx context.Context, args []string) int {
	const cmd = "profile.export"
	all := len(args) == 2 && args[1] == "--all"
	single := len(args) == 1 && r.profile != ""
	if (!single && !all) || (all && r.profile != "") || strings.HasPrefix(args[0], "-") || args[0] == "" || r.bindIP != "" {
		if r.render.mode == outputHuman {
			fmt.Fprintln(r.render.err, "请指定输出文件，并用 --profile NAME 或 --all 选择导出范围。")
		}
		return r.render.failure(cmd, invalidArgument(errors.New("explicit export scope required")))
	}
	count, err := r.store.ExportProfiles(ctx, args[0], r.profile)
	if err != nil {
		if r.render.mode == outputHuman {
			switch {
			case errors.Is(err, os.ErrExist):
				fmt.Fprintln(r.render.err, "目标文件已存在，请选择其他文件名。")
			case errors.Is(err, config.ErrConfigPublishedDurabilityUnknown):
				fmt.Fprintln(r.render.err, "文件已发布，持久化结果未确认，请核对。")
			default:
				fmt.Fprintln(r.render.err, "请检查选定的账号、输出目录和文件权限。")
			}
		}
		return r.render.failure(cmd, configFailure(err))
	}
	if r.render.mode == outputHuman {
		fmt.Fprintf(r.render.out, "已导出 %d 个账号配置。文件含用户名，请妥善保管。\n", count)
	}
	return r.render.success(cmd, map[string]int{"exported": count})
}

func (r commandRuntime) importProfiles(ctx context.Context, args []string) int {
	const cmd = "profile.import"
	bad := func() int {
		if r.render.mode == outputHuman {
			fmt.Fprintln(r.render.err, "用法：profile import FILE [--skip-existing] [--credential NAME=env:VAR|file:ABS|prompt] [--yes]")
		}
		return r.render.failure(cmd, invalidArgument(errors.New("invalid import arguments")))
	}
	if len(args) == 0 || args[0] == "" || strings.HasPrefix(args[0], "-") || r.bindIP != "" || r.profile != "" {
		return bad()
	}
	skip := false
	flags := []string{}
	for _, arg := range args[1:] {
		if arg == "--skip-existing" {
			if skip {
				return bad()
			}
			skip = true
		} else {
			flags = append(flags, arg)
		}
	}
	opts, err := parseMigrationArguments(flags)
	if err != nil {
		return bad()
	}
	for _, ref := range opts.credentials {
		if ref.Provider == config.ProviderKeyring {
			return bad()
		}
	}
	if ctx.Err() != nil {
		return r.render.failure(cmd, ctx.Err())
	}
	plan, err := r.store.PreviewImport(args[0], skip, opts.credentials)
	if err != nil {
		if r.render.mode == outputHuman {
			fmt.Fprintln(r.render.err, "请检查导入文件、配置和凭据映射。")
		}
		return r.render.failure(cmd, configFailure(err))
	}
	report := plan.Report()
	if r.render.mode == outputHuman {
		rows := make([][]string, 0, len(report.Items))
		for _, item := range report.Items {
			rows = append(rows, []string{item.Name, item.Action, string(item.Provider), fmt.Sprint(item.Default)})
		}
		renderTable(r.render.out, r.palette(), []string{"PROFILE", "ACTION", "PROVIDER", "NEW DEFAULT"}, rows, nil)
		if !report.Ready {
			fmt.Fprintln(r.render.err, "同名项可用 --skip-existing 跳过，每个新增项需要 --credential NAME=env:VAR|file:ABS|prompt。")
		}
		if !opts.yes {
			fmt.Fprintln(r.render.out, "仅预览，未写入。核对后使用 --yes 提交。")
		}
	}
	if opts.yes {
		err = r.store.ApplyImport(ctx, plan)
		report = plan.Report()
		if err != nil {
			if r.render.mode == outputHuman {
				if report.Applied {
					fmt.Fprintln(r.render.err, "配置已发布，持久化结果未确认，请核对。")
				} else {
					fmt.Fprintln(r.render.err, "未提交，请重新检查配置并预览。")
				}
			}
			return r.render.failureWithDetails(cmd, configFailure(err), wireErrorDetails{Import: &report})
		}
		if r.render.mode == outputHuman {
			fmt.Fprintf(r.render.out, "已新增 %d 项，跳过 %d 项。\n", report.Added, report.Skipped)
		}
	}
	return r.render.success(cmd, report)
}

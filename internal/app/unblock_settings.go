package app

import (
    "slices"
)

// Keep all controls in a separate file using Cloudy's original settings kit.
func (a *app) unblockSettings(k *settingsKit) {
    s := &a.settings
    k.group("灰色歌曲音源", func() {
        k.row("启用音源解析", "只在网易云没有完整音源时匹配第三方音乐，不更改系统代理", func() {
            k.toggle("unblock-enabled", "启用音源解析", &s.UnblockEnabled, a.unblockState == nil, a.applyUnblockSettings)
        })
        k.sub("音源匹配方式", "快速匹配选择最先响应的音源；按优先级依次尝试；优先音质会等待全部音源，耗时可能较长", s.UnblockEnabled && a.unblockState != nil, func() {
            labels := []string{"快速匹配", "按优先级", "优先音质"}
            modes := []string{"fast", "ordered", "quality"}
            chosen := labels[0]
            for i, mode := range modes {
                if mode == s.UnblockMode {
                    chosen = labels[i]
                }
            }
            k.choose("unblock-mode", "音源匹配方式", chosen, labels, func(i int) {
                s.UnblockMode = modes[i]
                a.applyUnblockSettings()
                a.changed()
            })
        })
        for _, option := range a.orderedUnblockSourceOptions() {
            selected := slices.Contains(s.UnblockSources, option.id)
            k.sub(option.label, option.desc, s.UnblockEnabled && a.unblockState != nil, func() {
                k.toggle("unblock-"+option.id, option.label, &selected, false, func() {
                    a.setUnblockSource(option.id, selected)
                })
            })
        }
    })
    if s.UnblockEnabled && s.UnblockMode == "ordered" && len(s.UnblockSources) > 1 && a.unblockState != nil {
        k.group("音源优先级", func() {
            for i, id := range normalizeUnblockSources(s.UnblockSources) {
                var label string
                for _, option := range unblockSourceOptions {
                    if option.id == id {
                        label = option.label
                        break
                    }
                }
                if label == "" {
                    continue
                }
                index := i
                id := id
                choices := make([]string, len(normalizeUnblockSources(s.UnblockSources)))
                for n := range choices {
                    choices[n] = "第 " + string(rune('1'+n)) + " 位"
                }
                k.row(label, "设置音源尝试顺序，第一位优先", func() {
                    k.choose("unblock-priority-"+id, label, choices[index], choices, func(to int) {
                        a.moveUnblockSource(id, to)
                        a.changed()
                    })
                })
            }
        })
    }
}

package app

import "slices"

// Styled using the app's existing setting rows; there is no custom UI widget.
func (a *app) unblockSettings(k *settingsKit) {
	s := &a.settings
	k.group("灰色歌曲音源", func() {
		k.row("启用音源解析", "仅在网易云无法提供完整音频时，尝试从选中的第三方音源匹配。不修改系统代理，不影响正常歌曲播放", func() {
			k.toggle("unblock-enabled", "启用音源解析", &s.UnblockEnabled, a.unblockState == nil, a.applyUnblockSettings)
		})
		for _, option := range unblockSourceOptions {
			selected := slices.Contains(s.UnblockSources, option.id)
			k.sub(option.label, option.desc, s.UnblockEnabled && a.unblockState != nil, func() {
				k.toggle("unblock-"+option.id, option.label, &selected, false, func() {
					a.setUnblockSource(option.id, selected)
				})
			})
		}
	})
}

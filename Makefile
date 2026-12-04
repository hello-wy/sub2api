.PHONY: build build-backend build-frontend test test-backend test-frontend test-frontend-critical

FRONTEND_CRITICAL_VITEST := \
	src/views/public/__tests__/TutorialSite.spec.ts \
	src/components/common/__tests__/PlatformIcon.spec.ts \
	src/components/user/monitor/__tests__/MonitorCard.spec.ts \
	src/components/layout/__tests__/AppSidebar.spec.ts \
	src/utils/__tests__/canvas-bridge.spec.ts \
	src/views/user/__tests__/CanvasView.spec.ts \
	src/views/admin/ops/components/__tests__/OpsErrorDetailsModal.spec.ts \
	src/views/admin/__tests__/DashboardView.spec.ts \
	src/components/modelPlaza/__tests__ \
	src/components/admin/usage/__tests__/BusinessAnalyticsPanel.spec.ts \
	src/components/admin/usage/__tests__/ConsumptionRevenuePanel.spec.ts \
	src/i18n/__tests__/localeKeyCompleteness.spec.ts \
	src/api/__tests__/client.spec.ts \
	src/api/__tests__/tokenRefresh.spec.ts \
	src/api/__tests__/keys.bulkUpdate.spec.ts \
	src/composables/__tests__/useModelWhitelist.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.transport.spec.ts \
	src/components/account/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts \
	src/components/account/__tests__/AccountBPSStatusCell.spec.ts \
	src/components/account/__tests__/AccountTodayStatsCell.spec.ts \
	src/constants/__tests__/platforms.spec.ts \
	src/components/account/__tests__/credentialsBuilder.platformCatalog.spec.ts \
	src/components/account/__tests__/CNProviderQuotaCell.spec.ts \
	src/components/account/__tests__/CreateAccountModal.spec.ts \
	src/components/account/__tests__/EditAccountModal.spec.ts \
	src/components/account/__tests__/credentialsBuilder.spec.ts \
	src/components/account/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts \
	src/components/keys/__tests__/BulkEditKeysModal.spec.ts \
	src/components/account/__tests__/CodexGatewayField.spec.ts \
	src/components/account/__tests__/CreateAccountModal.spec.ts \
	src/components/account/__tests__/EditAccountModal.spec.ts \
	src/components/account/__tests__/BulkEditAccountModal.spec.ts \
	src/components/account/__tests__/AccountTestModal.spec.ts \
	src/__tests__/integration/usage-reasoning-effort.spec.ts \
	src/components/admin/account/__tests__/AccountTestModal.spec.ts \
	src/components/admin/account/__tests__/IQTestModal.spec.ts \
	src/components/admin/account/__tests__/PelicanRecordsDashboard.spec.ts \
	src/components/admin/account/__tests__/ScheduledTestsPanel.pelican.spec.ts \
	src/components/admin/account/__tests__/ScheduledTestsPanel.group.spec.ts \
	src/components/admin/account/__tests__/AccountActionMenu.position.spec.ts \
	src/components/admin/account/__tests__/AccountTestModal.codexDiagnostics.spec.ts \
	src/components/admin/user/__tests__/UserPlatformQuotaModal.spec.ts \
	src/views/user/__tests__/KeysView.spec.ts \
	src/api/__tests__/channelMonitorV2.spec.ts \
	src/views/auth/__tests__/LinuxDoCallbackView.spec.ts \
	src/views/auth/__tests__/WechatCallbackView.spec.ts \
	src/views/user/__tests__/PaymentView.spec.ts \
	src/views/user/__tests__/PaymentResultView.spec.ts \
	src/views/user/__tests__/ChannelStatusView.mode.spec.ts \
	src/components/admin/monitor/__tests__/MonitorSortDialog.spec.ts \
	src/components/user/profile/__tests__/ProfileInfoCard.spec.ts \
	src/components/user/profile/__tests__/ProfileIdentityBindingsSection.spec.ts \
	src/views/admin/__tests__/SettingsView.spec.ts \
	src/views/admin/__tests__/UsersView.spec.ts \
	src/views/admin/settings/__tests__/WelfareExcludedUsers.spec.ts \
	src/views/public/__tests__/LeaderboardView.spec.ts \
	src/views/admin/__tests__/AccountsView.priorityColumn.spec.ts \
	src/features/channel-monitor-v2/__tests__/designSystem.structure.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorFormat.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorZoom.spec.ts \
	src/components/admin/channel/__tests__/PricingEntryCard.modelDefaultPrice.spec.ts

# 一键编译前后端
build: build-backend build-frontend

# 编译后端（复用 backend/Makefile）
build-backend:
	@$(MAKE) -C backend build

# 编译前端（需要已安装依赖）
build-frontend:
	@pnpm --dir frontend run build

# 运行测试（后端 + 前端）
test: test-backend test-frontend

test-backend:
	@$(MAKE) -C backend test

test-frontend:
	@pnpm --dir frontend run lint:check
	@pnpm --dir frontend run typecheck
	@$(MAKE) test-frontend-critical

test-frontend-critical:
	@pnpm --dir frontend exec vitest run $(FRONTEND_CRITICAL_VITEST)

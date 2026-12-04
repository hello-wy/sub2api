//go:build integration

package repository

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

func (s *UsageLogRepoSuite) TestAccountTodayCacheHitRate() {
	user := mustCreateUser(s.T(), s.client, &service.User{Email: "account-cache@test.com"})
	key := mustCreateApiKey(s.T(), s.client, &service.APIKey{UserID: user.ID, Key: "sk-account-cache", Name: "k"})
	first := mustCreateAccount(s.T(), s.client, &service.Account{Name: "cache-first"})
	second := mustCreateAccount(s.T(), s.client, &service.Account{Name: "cache-second"})
	empty := mustCreateAccount(s.T(), s.client, &service.Account{Name: "cache-empty"})
	today := timezone.Today()

	insert := func(accountID int64, usage service.UsageLog) {
		usage.UserID = user.ID
		usage.APIKeyID = key.ID
		usage.AccountID = accountID
		usage.RequestID = uuid.NewString()
		usage.Model = "claude-3"
		_, err := s.repo.Create(s.ctx, &usage)
		s.Require().NoError(err)
	}
	insert(first.ID, service.UsageLog{CreatedAt: today, InputTokens: 20, OutputTokens: 60, CacheCreationTokens: 10, CacheReadTokens: 70})
	insert(first.ID, service.UsageLog{CreatedAt: today, InputTokens: 40, OutputTokens: 100, CacheCreationTokens: 60})
	insert(first.ID, service.UsageLog{CreatedAt: today.Add(-time.Hour), CacheReadTokens: 100})
	insert(second.ID, service.UsageLog{CreatedAt: today, InputTokens: 100})
	insert(empty.ID, service.UsageLog{CreatedAt: today, OutputTokens: 30})

	const firstRate = 0.35
	stats, err := s.repo.GetAccountTodayStats(s.ctx, first.ID)
	s.Require().NoError(err)
	s.Require().NotNil(stats.CacheHitRate())
	s.Equal(firstRate, *stats.CacheHitRate())

	batch, err := s.repo.GetAccountWindowStatsBatch(s.ctx, []int64{first.ID, second.ID, empty.ID}, today)
	s.Require().NoError(err)
	s.Require().NotNil(batch[first.ID].CacheHitRate())
	s.Equal(firstRate, *batch[first.ID].CacheHitRate())
	s.Require().NotNil(batch[second.ID].CacheHitRate())
	s.Zero(*batch[second.ID].CacheHitRate())
	s.Nil(batch[empty.ID].CacheHitRate())
}

package domain

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
)

func TestEmailVerificationNextResendAt(t *testing.T) {
	lastSentAt := kernel.NewTimestamp(time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC))

	cases := map[int]time.Duration{
		0:  MinResendCooldown,
		1:  2 * MinResendCooldown,
		2:  4 * MinResendCooldown,
		3:  8 * MinResendCooldown,
		4:  16 * MinResendCooldown,
		5:  MaxResendCooldown,
		64: MaxResendCooldown,
	}

	for resendCount, cooldown := range cases {
		t.Run(fmt.Sprintf("should wait %s after %d resends", cooldown, resendCount), func(t *testing.T) {
			verification := RehydrateEmailVerification(RehydrateEmailVerificationParams{
				UserID:      kernel.NewUUID(uuid.New()),
				ResendCount: resendCount,
				LastSentAt:  lastSentAt,
			})

			assert.Equal(t, kernel.NewTimestamp(lastSentAt.Time().Add(cooldown)), verification.NextResendAt())
		})
	}
}

func TestEmailVerificationRecordResend(t *testing.T) {
	t.Run("should count the resend and restart the cooldown from the sent time", func(t *testing.T) {
		verification := RehydrateEmailVerification(RehydrateEmailVerificationParams{
			UserID:      kernel.NewUUID(uuid.New()),
			ResendCount: 1,
			LastSentAt:  kernel.NewTimestamp(time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)),
		})
		sentAt := kernel.NewTimestamp(time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC))

		verification.RecordResend(sentAt)

		assert.Equal(t, 2, verification.ResendCount())
		assert.Equal(t, kernel.NewTimestamp(sentAt.Time().Add(4*MinResendCooldown)), verification.NextResendAt())
	})
}

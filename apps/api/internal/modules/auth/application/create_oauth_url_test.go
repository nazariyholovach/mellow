package application

import (
	"testing"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateOAuthURL(t *testing.T) {
	input := CreateOAuthURLInput{
		Provider: domain.OAuthProviderGoogle,
	}

	t.Run("should create url with new state and verifier every time", func(t *testing.T) {
		provider := NewMockOAuthProvider(t)
		provider.EXPECT().AuthURL(mock.Anything, mock.Anything).RunAndReturn(func(state, verifier string) string {
			return "https://provider.test?state=" + state + "&verifier=" + verifier
		})
		createOAuthURL := NewCreateOAuthURL(map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider})

		first, err := createOAuthURL.Execute(input)
		require.NoError(t, err)

		second, err := createOAuthURL.Execute(input)
		require.NoError(t, err)

		assert.Equal(t, "https://provider.test?state="+first.State+"&verifier="+first.Verifier, first.URL.String())
		assert.GreaterOrEqual(t, len(first.Verifier), 43)
		assert.NotEqual(t, first.State, second.State)
		assert.NotEqual(t, first.Verifier, second.Verifier)
	})

	t.Run("should return error when provider url is invalid", func(t *testing.T) {
		provider := NewMockOAuthProvider(t)
		provider.EXPECT().AuthURL(mock.Anything, mock.Anything).Return("not-a-url")

		output, err := NewCreateOAuthURL(map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider}).Execute(input)

		assert.ErrorIs(t, err, kernel.ErrInvalidURL)
		assert.Nil(t, output)
	})

	t.Run("should reject unknown provider", func(t *testing.T) {
		output, err := NewCreateOAuthURL(map[domain.OAuthProviderName]OAuthProvider{}).Execute(input)

		assert.ErrorIs(t, err, ErrUnknownOAuthProvider)
		assert.Nil(t, output)
	})
}

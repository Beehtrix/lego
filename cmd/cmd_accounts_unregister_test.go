package cmd

import (
	"testing"

	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_resolveAccountServer(t *testing.T) {
	const (
		staging    = "https://acme-staging-v02.api.letsencrypt.org/directory"
		production = "https://acme-v02.api.letsencrypt.org/directory"
	)

	testCases := []struct {
		desc        string
		accounts    []ListAccount
		accountID   string
		expected    string
		expectedErr string
	}{
		{
			desc:      "no account at all",
			accountID: "demo",
			expected:  "",
		},
		{
			desc:      "no account with this ID",
			accounts:  []ListAccount{{Account: &storage.Account{ID: "other", Server: staging}}},
			accountID: "demo",
			expected:  "",
		},
		{
			desc:      "an account with a different ID under the default server only",
			accounts:  []ListAccount{{Account: &storage.Account{ID: "other", Server: production}}},
			accountID: "demo",
			expected:  "",
		},
		{
			desc:      "one account with this ID, on another server",
			accounts:  []ListAccount{{Account: &storage.Account{ID: "demo", Server: staging}}},
			accountID: "demo",
			expected:  staging,
		},
		{
			desc: "two accounts with this ID, on two servers",
			accounts: []ListAccount{
				{Account: &storage.Account{ID: "demo", Server: staging}},
				{Account: &storage.Account{ID: "demo", Server: production}},
			},
			accountID:   "demo",
			expectedErr: `several accounts are named "demo" (` + staging + `, ` + production + `): add --server to choose one`,
		},
		{
			desc: "one account with this ID, next to accounts with other IDs",
			accounts: []ListAccount{
				{Account: &storage.Account{ID: "other", Server: production}},
				{Account: &storage.Account{ID: "demo", Server: staging}},
			},
			accountID: "demo",
			expected:  staging,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			server, err := resolveAccountServer(test.accounts, test.accountID)

			if test.expectedErr != "" {
				require.EqualError(t, err, test.expectedErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, server)
		})
	}
}

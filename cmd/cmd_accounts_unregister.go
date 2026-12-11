package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/prompt"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/log"
	"github.com/urfave/cli/v3"
)

func createAccountUnregister() *cli.Command {
	return &cli.Command{
		Name:   "unregister",
		Usage:  "Deactivate/unregister an account and archive its files.",
		Action: accountUnregister,
		Flags:  flags.CreateUnregisterFlags(),
	}
}

func accountUnregister(ctx context.Context, cmd *cli.Command) error {
	accountID := storage.GetEffectiveAccountID(cmd.String(flags.FlgEmail), cmd.String(flags.FlgAccountID))

	basePath := cmd.String(flags.FlgPath)

	server := cmd.String(flags.FlgServer)

	if !cmd.IsSet(flags.FlgServer) {
		// an account ID is only unique among the accounts of one server, and the servers are
		// folders in the storage, so the account is looked up by its ID in every folder
		accounts, err := readAccounts(basePath)
		if err != nil {
			return fmt.Errorf("read the accounts: %w", err)
		}

		server, err = resolveAccountServer(accounts, accountID)
		if err != nil {
			return err
		}
	}

	log.Info("Unregistering account.",
		slog.String("account", accountID),
		slog.String("email", cmd.String(flags.FlgEmail)),
		slog.String("server", server),
	)

	if !prompt.Confirm("Do you want to proceed?") {
		log.Info("Aborting.")
		return nil
	}

	keyType, err := certcrypto.ToKeyType(cmd.String(flags.FlgKeyType))
	if err != nil {
		return err
	}

	accountsStorage := storage.NewAccountsStorage(basePath)

	exists, err := accountsStorage.Exists(server, cmd.String(flags.FlgEmail), cmd.String(flags.FlgAccountID))
	if err != nil {
		return fmt.Errorf("exist account: %w", err)
	}

	if !exists {
		return errors.New("account does not exist")
	}

	account, err := accountsStorage.Get(server, keyType, cmd.String(flags.FlgEmail), cmd.String(flags.FlgAccountID))
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if account.Registration == nil {
		return fmt.Errorf("the account %s is not registered", account.GetID())
	}

	client, err := newClient(cmd, account)
	if err != nil {
		return fmt.Errorf("set up client: %w", err)
	}

	err = client.Registration.DeleteRegistration(ctx)
	if err != nil {
		return fmt.Errorf("could not deactivate the account: %w", err)
	}

	archiver := storage.NewArchiver(basePath)

	err = archiver.Account(account)
	if err != nil {
		return errors.Join(errors.New("the account has been deactivated but its files have not been archived"), err)
	}

	return nil
}

// resolveAccountServer returns the server of the only stored account with this ID.
// It returns an empty string when no account has this ID, so that the caller keeps the server
// from the command line (the default one), and an error when several servers have such an account.
func resolveAccountServer(accounts []ListAccount, accountID string) (string, error) {
	var servers []string

	seen := map[string]bool{}

	for _, account := range accounts {
		if account.GetID() != accountID || account.Server == "" || seen[account.Server] {
			continue
		}

		seen[account.Server] = true
		servers = append(servers, account.Server)
	}

	switch len(servers) {
	case 0:
		return "", nil
	case 1:
		return servers[0], nil
	default:
		return "", fmt.Errorf("several accounts are named %q (%s): add --server to choose one", accountID, strings.Join(servers, ", "))
	}
}

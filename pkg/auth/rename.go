package auth

import "fmt"

// EnsureUsername fills in the account handle when it is missing, using the
// supplied lookup.
//
// It is a no-op for an account that already has a handle, and it never
// overwrites one.
func (s *TokenStore) EnsureUsername(acc *Account, lookup func() (string, error)) error {
	if acc == nil || acc.Username != "" {
		return nil
	}
	name, err := lookup()
	if err != nil {
		return err
	}
	if name == "" {
		return nil
	}
	if err := s.RenameAccount(acc.Username, name); err != nil {
		return err
	}
	acc.Username = name
	return nil
}

// RenameAccount changes the key an account is stored under.
//
// It exists to fill in a handle that was stored empty: before bb learned
// that Bitbucket's account object carries the handle in "nickname" (and not
// in "username"), every stored account had an empty username — including the
// map key it is filed under.
func (s *TokenStore) RenameAccount(oldName, newName string) error {
	if oldName == newName {
		return nil
	}
	return s.withLock(func(tf *tokenFile) error {
		acc, ok := tf.Accounts[oldName]
		if !ok {
			return fmt.Errorf("account %q not found in store", oldName)
		}
		delete(tf.Accounts, oldName)
		acc.Username = newName
		tf.Accounts[newName] = acc
		if tf.ActiveAccount == oldName {
			tf.ActiveAccount = newName
		}
		return nil
	})
}

package chain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMakeChain_VerifyUserAttributesOrder(t *testing.T) {
	ch := MakeChain(nil, nil)

	indexOf := func(target RealmUserHandler) int {
		for i, h := range ch.handlers {
			switch target.(type) {
			case *SyncUserIdentityProviders:
				if _, ok := h.(*SyncUserIdentityProviders); ok {
					return i
				}
			case *VerifyUserAttributes:
				if _, ok := h.(*VerifyUserAttributes); ok {
					return i
				}
			case *SendActionsEmail:
				if _, ok := h.(*SendActionsEmail); ok {
					return i
				}
			case *ObserveUser:
				if _, ok := h.(*ObserveUser); ok {
					return i
				}
			case *CleanupResource:
				if _, ok := h.(*CleanupResource); ok {
					return i
				}
			}
		}

		return -1
	}

	syncIdPs := indexOf(&SyncUserIdentityProviders{})
	verify := indexOf(&VerifyUserAttributes{})
	cleanup := indexOf(&CleanupResource{})

	require.NotEqual(t, -1, syncIdPs, "SyncUserIdentityProviders missing from chain")
	require.NotEqual(t, -1, verify, "VerifyUserAttributes missing from chain")
	require.NotEqual(t, -1, cleanup, "CleanupResource missing from chain")

	assert.Less(t, syncIdPs, verify, "VerifyUserAttributes must follow SyncUserIdentityProviders")
	assert.Less(t, verify, cleanup, "VerifyUserAttributes must precede CleanupResource")

	sendEmail := indexOf(&SendActionsEmail{})
	require.NotEqual(t, -1, sendEmail, "SendActionsEmail missing from chain")
	assert.Less(t, verify, sendEmail, "SendActionsEmail must follow VerifyUserAttributes")
	assert.Less(t, sendEmail, cleanup, "SendActionsEmail must precede CleanupResource")

	observe := indexOf(&ObserveUser{})
	require.NotEqual(t, -1, observe, "ObserveUser missing from chain")
	assert.Less(t, sendEmail, observe, "ObserveUser must follow SendActionsEmail")
	assert.Less(t, observe, cleanup, "ObserveUser must precede CleanupResource")
}

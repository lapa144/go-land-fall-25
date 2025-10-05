//go:build !solution

package retryupdate

import (
	"errors"

	"github.com/gofrs/uuid"
	"gitlab.com/slon/shad-go/03-Interfaces/retryupdate/kvapi"
)

func UpdateValue(
	c kvapi.Client,
	key string,
	updateFn func(oldValue *string) (newValue string, err error),
) error {
outer:
	for {
		var (
			oldValue    *string
			oldVersion  uuid.UUID
			lastVersion uuid.UUID
		)

		for {
			resp, err := c.Get(&(kvapi.GetRequest{Key: key}))
			if err != nil {
				var (
					auth   *kvapi.AuthError
					apiErr *kvapi.APIError
				)

				switch {
				case errors.Is(err, kvapi.ErrKeyNotFound):
					oldValue = nil
					oldVersion = uuid.Nil
				case errors.As(err, &auth):
					return err
				case errors.As(err, &apiErr):
					continue
				default:
					continue
				}
			} else {
				oldValue = &resp.Value
				oldVersion = resp.Version
			}

			break
		}

		newValue, err := updateFn(oldValue)
		if err != nil {
			return err
		}

	setLoop:
		for {
			newVersion := uuid.Nil
			if oldVersion != uuid.Nil {
				newVersion = uuid.Must(uuid.NewV4())
			}

			_, err := c.Set(&kvapi.SetRequest{
				Key:        key,
				Value:      newValue,
				OldVersion: oldVersion,
				NewVersion: newVersion,
			})
			if err == nil {
				return nil
			}

			var (
				auth     *kvapi.AuthError
				conflict *kvapi.ConflictError
				apiErr   *kvapi.APIError
			)

			switch {
			case errors.Is(err, kvapi.ErrKeyNotFound):
				nv, uerr := updateFn(nil)
				if uerr != nil {
					return uerr
				}

				newValue = nv

				_, err = c.Set(&kvapi.SetRequest{
					Key:        key,
					Value:      newValue,
					OldVersion: uuid.Nil,
					NewVersion: uuid.Nil,
				})
				if err == nil {
					return nil
				}

				if errors.As(err, &auth) {
					return err
				}

				continue outer

			case errors.As(err, &auth):
				return err

			case errors.As(err, &conflict):
				if lastVersion != uuid.Nil && conflict.ExpectedVersion == lastVersion {
					return nil
				}

				continue outer

			case errors.As(err, &apiErr):
				lastVersion = newVersion
				continue setLoop

			default:
				lastVersion = newVersion
				continue setLoop
			}
		}
	}
}

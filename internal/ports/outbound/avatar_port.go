package outbound

import "1337B04RD/internal/domain/model"

type AvatarProvider interface {
	GetRandomAvatar() (model.Avatar, error)
}

package user

import (
	"fyne.io/fyne/v2/data/binding"

	"errors"
	"fmt"

	"github.com/YhhVTF/ping-msg/log"
	prot "github.com/YhhVTF/ping-msg/protocol"
)

// Data of a user
type User struct {
	Bio        string
	MemberOf   []int
	Pfp        []byte
	Username   string
	Visibility prot.UserVisibility

	AvatarFilename string
	DecorationID   string
}

// Bindings to data of a user
type UserBind struct {
	Pfp      binding.Bytes
	Username binding.String
}

// Data about the client's user and other user data received from the server
type UserCache struct {
	// Cache of this client's user, this same pointer should also be present in Users at any time after logging in
	ThisUser *User
	// Cache of other users' data
	//  Key (string) - Username
	//  Val (User) - User data
	Users map[string]*User
	// Binding to cache of other users' data
	UsersBind map[string]*UserBind

	//Held in memory:
	PendingAuthType prot.RequestWhat
	PendingUsername string
	PendingPassword string
}

// Caches all avaliable data of a user
func (u *UserCache) CacheUserBack(userRaw prot.UserRaw) {
	log.Info.Printf("Caching back user data of %s\n", userRaw.Username)

	user, exists := u.Users[userRaw.Username]
	if !exists {
		user = &User{}
		u.UsersBind[userRaw.Username] = &UserBind{}
		user.Username = userRaw.Username
		u.Users[userRaw.Username] = user
		u.UsersBind[userRaw.Username] = newUserBind(user)
	} else {
		u.UsersBind[user.Username].Username.Set(userRaw.Username)
	}
	user.Bio = userRaw.Bio
	user.MemberOf = userRaw.MemberOf
	user.Visibility = userRaw.Visibility

	if user.DecorationID == "" {
		user.DecorationID = "none"
	}
}

// Caches only the data of a user required to render a message from or card of them
func (u *UserCache) CacheUserFront(usernames []string) {
	for _, username := range usernames {
		if _, exists := u.Users[username]; !exists {
			log.Info.Printf("Caching front user data of %s\n", username)

			u.Users[username] = &User{Username: username}
			u.UsersBind[username] = newUserBind(u.Users[username])
		}
	}
}

func newUserBind(user *User) *UserBind {
	return &UserBind{
		Pfp:      binding.BindBytes(&user.Pfp),
		Username: binding.BindString(&user.Username),
	}
}

func NewUserCache() *UserCache {
	return &UserCache{
		Users:     make(map[string]*User),
		UsersBind: make(map[string]*UserBind),
	}
}

func (u *UserCache) SetPfp(username string, data []byte) {
	u.CacheUserFront([]string{username})
	if err := u.UsersBind[username].Pfp.Set(data); err != nil {
		log.Error.Printf("Failed to set profile picture of %s: %s\n", username, err)
	}
}

func (u *UserCache) BeginAuthentication(
	authType prot.RequestWhat,
	username string,
	password string,
) {
	u.PendingAuthType = authType
	u.PendingUsername = username
	u.PendingPassword = password
}

func (u *UserCache) SetThisUser(username string) error {
	if _, exists := u.Users[username]; !exists {
		return errors.New(fmt.Sprintf("User %s does not exist in cache", username))
	}
	u.ThisUser = u.Users[username]
	return nil
}

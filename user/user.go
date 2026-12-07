package user

import (
	"image"
	"io/fs"

	"fyne.io/fyne/v2/data/binding"

	"errors"
	"fmt"

	"github.com/YhhVTF/ping-msg/log"
	"github.com/YhhVTF/ping-msg/pfp"
	prot "github.com/YhhVTF/ping-msg/protocol"
)

// Data of a user
type User struct {
	Bio      string
	MemberOf []int
	// Processed Pfp (PNG)
	Pfp []byte
	// Decoded and circle-masked version of Pfp
	PfpImage   image.Image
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

	// Usernames whose profile pictures have already been requested from the server this session
	PfpRequested map[string]struct{}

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
		Users:        make(map[string]*User),
		UsersBind:    make(map[string]*UserBind),
		PfpRequested: make(map[string]struct{}),
	}
}

func (u *UserCache) SetPfp(username string, data []byte) {
	u.CacheUserFront([]string{username})

	var img image.Image
	if len(data) > 0 {
		var err error
		img, err = pfp.Decode(data)
		if err != nil {
			log.Error.Printf("Failed to decode profile picture of %s: %s\n", username, err)
			return
		}
	}

	if err := u.UsersBind[username].Pfp.Set(data); err != nil {
		log.Error.Printf("Failed to set profile picture of %s: %s\n", username, err)
	}
	u.Users[username].PfpImage = img
}

func (u *UserCache) PfpOf(username string) image.Image {
	if usr, exists := u.Users[username]; exists {
		return usr.PfpImage
	}
	return nil
}

func (u *UserCache) LoadLocalPfp(username string) {
	data, err := pfp.Load(pfp.Dir, username)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Error.Printf("Failed to load saved profile picture of %s: %s\n", username, err)
		}
		return
	}
	u.SetPfp(username, data)
}

// Returns those of usernames whos profile pictures havent been requested yet
func (u *UserCache) PfpsToRequest(usernames []string) []string {
	var wanted []string
	for _, username := range usernames {
		if _, requested := u.PfpRequested[username]; requested {
			continue
		}
		u.PfpRequested[username] = struct{}{}
		wanted = append(wanted, username)
	}
	return wanted
}

func (u *UserCache) ForgetPfpRequests() {
	u.PfpRequested = make(map[string]struct{})
}

func (u *UserCache) SaveLocalPfp(username string, data []byte) {
	var err error
	if len(data) ==  0 {
		err = pfp.Remove(pfp.Dir, username)
	} else {
		err = pfp.Save(pfp.Dir, username, data)
	}
	if err != nil {
		log.Error.Printf("Failed to save profile picture of %s: %s\n", username, err)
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

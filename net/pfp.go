package net

import (
	"fyne.io/fyne/v2"

	"github.com/YhhVTF/ping-msg/gui"
	"github.com/YhhVTF/ping-msg/log"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

//requestPFps asks the server for the profile pictures of those of usernames
func requestPfps(gui *gui.GUI, u *user.UserCache, usernames []string) {
	wanted := u.PfpsToRequest(usernames)

	for len(wanted) > 0 {
		n := min(len(wanted), prot.PfpMaxUsernamesPerGet)
		request := prot.PfpRequest{Type: prot.PfpRequestGet, Usernames: wanted[:n]}
		if !gui.SendPfpRequest(request) {
			log.Error.Printf("Failed to queue a request for profile pictures\n")
			return
		}
		wanted = wanted[n:]
	}
}

func handlePfpResponse(resp *prot.PfpResponse, gui *gui.GUI, u *user.UserCache) {
	pictures := make(map[string][]byte, len(resp.Pfps))
	for _, pfp := range resp.Pfps {
		pictures[pfp.Username] = pfp.Data
	}

	fyne.Do(func() {
		for _, username := range resp.Usernames {
			//A user with no entry in pictures has no pfp
			data := pictures[username]

			u.SetPfp(username, data)
			if u.ThisUser != nil && username == u.ThisUser.Username {
				u.SaveLocalPfp(username, data)
			}
		}
		gui.RefreshPfps()
	})
}
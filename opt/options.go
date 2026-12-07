package options

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/YhhVTF/ping-msg/log"
)

type ButtonTextOptions struct {
	Label string `json:"label"`
}

type ButtonOptions struct{}

type CardTextOptions struct {
	Subtitle string `json:"subtitle"`
	Title    string `json:"title"`
}

type DialogTextOptions struct {
	Buttons []ButtonTextOptions `json:"buttons"`
	Prompt  string              `json:"prompt"`
	Title   string              `json:"title"`
}

type DialogLoginTextOptions struct {
	// Kept for compatibility
	Buttons []ButtonTextOptions `json:"buttons"`
	// Label of the button that creates a new account
	ButtonCreate ButtonTextOptions `json:"button_create"`
	// Placeholder of the password entry
	EntryPassword EntryTextOptions `json:"entry_password"`
	// Shown in place of Prompt when the entered details are invalid
	Errors LoginErrorTextOptions `json:"errors"`
	Prompt string                `json:"prompt"`
	Title  string                `json:"title"`
}

type LoginErrorTextOptions struct {
	PasswordLength string `json:"password_length"`
	UsernameEmpty  string `json:"username_empty"`
	UsernameLength string `json:"username_length"`
}

type ProfileTextOptions struct {
	ButtonChange ButtonTextOptions       `json:"button_change"`
	ButtonRemove ButtonTextOptions       `json:"button_remove"`
	CardSubtitle string                  `json:"card_subtitle"`
	CardTitle    string                  `json:"card_title"`
	Errors       ProfileErrorTextOptions `json:"errors"`
}

type ProfileErrorTextOptions struct {
	Dimensions  string `json:"dimensions"`
	Offline     string `json:"offline"`
	Rejected    string `json:"rejected"`
	Save        string `json:"save"`
	TooLarge    string `json:"too_large"`
	Unsupported string `json:"unsupported"`
}

type DialogOptions struct {
	Size []float32 `json:"size"`
}

type EntryTextOptions struct {
	Label string `json:"label"`
}

type EntryOptions struct{}

type GUITextOptions struct {
	Tabs                    TabTextOptions         `json:"tabs"`
	OptionCardAudio         AudioTextOptions       `json:"optioncard_audio"`
	ButtonAttach            ButtonTextOptions      `json:"button_attach"`
	ButtonCreateChat        ButtonTextOptions      `json:"button_create_chat"`
	ButtonJoinChat          ButtonTextOptions      `json:"button_join_chat"`
	ButtonSend              ButtonTextOptions      `json:"button_send"`
	DialogConnIssues        DialogTextOptions      `json:"dialog_connection_issues"`
	DialogJoinChat          DialogTextOptions      `json:"dialog_join_chat"`
	DialogJoinChatAltPrompt string                 `json:"dialog_join_chat_altprompt"`
	DialogLogin             DialogLoginTextOptions `json:"dialog_login"`
	DialogLoginAltPrompt    string                 `json:"dialog_login_altprompt"`
	EntryMessage            EntryTextOptions       `json:"entry_message"`
	EntryUsername           EntryTextOptions       `json:"entry_username"`
	Greeting                GreetingTextOptions    `json:"greeting"`
	ReplyBar                ReplyBarTextOptions    `json:"reply_bar"`
	LabelChats              string                 `json:"label_chats"`
	LabelDMs                string                 `json:"label_dms"`
	OptionCardLanguage      CardTextOptions        `json:"optioncard_language"`
	OptionCardProfile       ProfileTextOptions     `json:"optioncard_profile"`
	Window                  WindowTextOptions      `json:"window"`
	WindowOptions           WindowTextOptions      `json:"window_options"`
}

type ReplyBarTextOptions struct {
	ReplyingTo string `json:"replying_to"`
}

type GreetingTextOptions struct {
	PlaceholderDeleted  string `json:"placeholder_deleted"`
	PlaceholderUnloaded string `json:"placeholder_noload"`
}

type TabTextOptions struct {
	General string `json:"general"`
	Profile string `json:"profile"`
	Audio   string `json:"audio"`
}

type AudioTextOptions struct {
	CardTitle    string `json:"card_title"`
	CardSubtitle string `json:"card_subtitle"`
	CheckEnabled string `json:"check_enabled"`
	LabelVolume  string `json:"label_volume"`
}

type AudioOptions struct {
	Enabled bool    `json:"enabled"`
	Volume  float64 `json:"volume"`
}

type GUIOptions struct {
	Audio            AudioOptions  `json:"audio"`
	DialogConnIssues DialogOptions `json:"dialog_connection_issues"`
	DialogJoinChat   DialogOptions `json:"dialog_join_chat"`
	DialogLogin      DialogOptions `json:"dialog_login"`
	Language         string        `json:"language"`
	SplitOffset      float64       `json:"split_offset"`
	Window           WindowOptions `json:"window"`
	WindowOptions    WindowOptions `json:"window_options"`
}

type NetOptions struct {
	InitialReconnCooldown int `json:"initial_reconn_cooldown"`
	ReconnCooldown        int `json:"reconn_cooldown"`
}

type Options struct {
	GUI     GUIOptions
	GUIText GUITextOptions
	Net     NetOptions
}

type WindowTextOptions struct {
	Title string `json:"title"`
}

type WindowOptions struct {
	Size []float32 `json:"size"`
}

func LoadOptions(pathToOptions string) (*Options, error) {
	log.Info.Printf("Loading options\n")

	opt := &Options{}

	// Open net options
	f, err := os.OpenFile(
		fmt.Sprintf("%s/net.json", pathToOptions), os.O_RDWR, 644,
	)
	if err != nil {
		log.Error.Printf("Failed to open net options: %s\n", err)
		return nil, err
	}

	// Decode net options
	decoder := json.NewDecoder(f)
	err = decoder.Decode(&opt.Net)
	if err != nil {
		log.Error.Printf("Failed to deocde net options: %s\n", err)
		return nil, err
	}

	// Open non text gui options
	f, err = os.OpenFile(
		fmt.Sprintf("%s/gui.json", pathToOptions), os.O_RDWR, 644,
	)
	if err != nil {
		log.Error.Printf("Failed to open gui options: %s\n", err)
		return nil, err
	}

	// Decode non text options
	decoder = json.NewDecoder(f)
	err = decoder.Decode(&opt.GUI)
	if err != nil {
		log.Error.Printf("Failed to deocde gui options: %s\n", err)
		return nil, err
	}

	engFile, err := os.Open(fmt.Sprintf("%s/text/english.json", pathToOptions))
	if err != nil {
		log.Error.Printf("Failed to open fallback english text options: %s\n", err)
		return nil, err
	}
	defer engFile.Close()

	decoder = json.NewDecoder(engFile)
	if err = decoder.Decode(&opt.GUIText); err != nil {
		log.Error.Printf("Failed to decode english text options: %s\n", err)
		return nil, err
	}

	if opt.GUI.Language != "" && opt.GUI.Language != "english" {
		langFilePath := fmt.Sprintf("%s/text/%s.json", pathToOptions, opt.GUI.Language)
		langFile, err := os.Open(langFilePath)
		if err == nil {
			defer langFile.Close()
			// DEcode over default english text
			// overwites the old text
			decoder = json.NewDecoder(langFile)
			_ = decoder.Decode(&opt.GUIText)
		} else {
			log.Error.Printf("Could not open language file %s, keeping english fallback: %s\n", langFilePath, err)
		}
	}

	return opt, nil
}

func (opt *Options) SaveGUI(pathToOptions string) error {
	log.Info.Printf("Saving GUI options\n")

	// Open gui options
	f, err := os.OpenFile(fmt.Sprintf("%s/gui.json", pathToOptions), os.O_CREATE|os.O_RDWR|os.O_TRUNC, 644)
	if err != nil {
		log.Error.Printf("Failed to open gui options: %s\n", err)
		return err
	}

	// Encode gui options and save them
	encoder := json.NewEncoder(f)
	err = encoder.Encode(opt.GUI)
	if err != nil {
		log.Error.Printf("Failed to encode and save gui options: %s\n", err)
		return err
	}

	return nil
}

func (opt *Options) SaveNet(pathToOptions string) error {
	log.Info.Printf("Saving Net options\n")

	// Open net options
	f, err := os.OpenFile(fmt.Sprintf("%s/net.json", pathToOptions), os.O_CREATE|os.O_RDWR|os.O_TRUNC, 644)
	if err != nil {
		log.Error.Printf("Failed to open net options: %s\n", err)
		return err
	}

	// Encode net options and save them
	encoder := json.NewEncoder(f)
	err = encoder.Encode(opt.Net)
	if err != nil {
		log.Error.Printf("Failed to encode and save net options: %s\n", err)
		return err
	}

	return nil
}

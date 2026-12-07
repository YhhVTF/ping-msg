# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.6.0] - 2026-11-29

### Added

- "Islands" framework for managing disconnected clumps of loaded messages
- Language akurik
- Message caching
- Remembering previous chats the user was in based on their username
- Accounts!, Creation and login buttons
- Profile pictures, shown next to each message
- Profile tab in the options screen for changing and removing your profile picture
- Earlier messages are now loaded when opening a chat
- Bar above the message entry showing which message(s) you are replying to, with a button to cancel each one
- Clicking the reply preview on a message scrolls to the message it replies to

### Changed

- Buttons reply, copy, edit and delete are now icon buttons
- Buttons reply, copy, edit and delete now appear only when hovering on a message
- Updated language gakotolo

### Fixed

- No longer crashes upon clicking the chats tab when logged in as a username that has previously joined chats
- No longer lags at a higher number of messages in chat
- No longer crashes upon clicking the chats tab when the server has no data for a chat the user has joined


## [0.5.2] - 2026-11-06

### Added

- Sound effect msgin - plays when client receives a message from another user
- Sound effect msgout - plays when client successfully sends a message

### Changed

- Button options is now an icon button
- Button options is now in the bottom left corner of sidebar
- Inverted Ping icon
- Updated language entish

### Removed

- Text option button_options

## [0.5.1] - 2026-11-05

### Added

- Language Jeu de Rôle Grandeur Nature de Français

### Fixed

- Focus now shifts to editing entry after pressing the edit button on a message
- Join and create buttons in the Chats tab of the sidebar now fill all avaliable horizontal space

## [0.5.0] - 2026-11-04

### Added

- Audio engine
- Markup formatting for message contents
- Option for sound effects volume
- Option for toggling sound effects
- Sound effect error - plays whenever an error is logged

### Changed

- Message contents and replied message contents are now rich text
- Missing text in language jsons have their English equivalents in their place during runtime

## [0.4.3] - 2026-09-04

### Added

- Options for the new join chat dialog, chat tab buttons and sidebar labels

### Changed

- Join and Create buttons, sidebar labels, and JoinChat dialog now use options
- Updated language english
- Updated language entish

## [0.4.2] - 2026-09-04

### Added

- Options for the new join chat dialog, chat tab buttons and sidebar labels

### Changed

- Join and Create buttons, sidebar labels, and JoinChat dialog now use options
- Updated language english
- Updated language entish

## [0.4.1] - 2026-09-03

### Added

- Ability to create chats
- Ability to join chats
- Create chat button in sidebar chats tab
- Labels at the top of each sidebar tab that show what each tab contains

### Fixed

- Not joining chat after a valid chat ID has been submitted in the JoinChat dialog

### Removed

- Hardcoded generic chat 1
- Shortcut Ctrl+Alt+N

## [0.4.0] - 2026-09-03

### Added

- Custom shortcuts
- Join chat button in the chats tab on the sidebar (not yet functional)
- Shortcut Ctrl+Alt+N: makes the generic chat appear in the sidebar chats tab
- Sidebar screen can now make chat metadata requests

### Changed

- Generic chat is now not visible in the sidebar chats tab by default
- Overhauled how users are handled

### Removed

- User IDs

## [0.3.2] - 2026-08-13

### Changed

- Options floating window now appears in the center of the Ping window

## [0.3.1] - 2026-08-12

### Added

- Sidebar with cards that open their respective chat when pressed

### Changed

- Main window size is now saved in options
- Options now save upon quiting Ping
- Ping now starts on a blank screen
- Sidebar width (split offset) is now saved in options
- Updated language Gakotolo

## [0.3.0] - 2026-08-11

### Added

- File picker now appears upon pressing the attach button (does nothing when file is selected for now)
- Partially implemented message caching and data binding for that caching
- Replying to messages
- User IDs, a user identifier independent of usernames

### Changed

- Options now save upon exiting the options screen
- Switched from TCP to Websocket for communication with the server

### Removed

- Ok button on connection issues dialog

## [0.2.1] - 2026-07-29

### Added

- Title to each option in the options screen

### Changed

- Migrated to fyne.Do threading model

### Fixed

- Cursor now appears at the end of text in an entry when editing a message
- Options screen text now changes with the language

## [0.2.0] - 2026-07-29

### Added

- Attachments button (not yet functional)
- Copying, editing and deleting messages
- Languages (3, English, Entish, Gakotolo)
- Options button
- Options loading system
- Options screen (not yet functional)
- Screen management system
- Time on messages

### Changed

- Bottom bar layout

### Fixed

- Connection issues dialog now auto dismisses after client connects to the server
- Giving focus back to the message entry after interacting with other widgets

## [0.1.1] - 2026-07-21

### Changed

- Default window size is now bigger
- Focus will now automatically shift to the message entry
- Usernames on messages are now displayed smaller

### Fixed

- Bug where the client would freeze if sending a message was attempted while not connected to the server

## [0.1.0] - 2026-07-21

### Added

- Audio assets although they aren't being used yet
- Changelog
- Protocol for communicating with server
- Receiving singular messages from server
- Sending messages to server
- Username prompt

### Changed

- Text in the message entry is now sent to the server when submitted

### Fixed

- No longer connects to the server over and over

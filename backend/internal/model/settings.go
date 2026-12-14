package model

type RoomSettings struct {
	Name        string
	Description string
	Admins      []UserID
}

func (settings RoomSettings) HasAdmin(userID UserID) bool {
	for _, admin := range settings.Admins {
		if admin == userID {
			return true
		}
	}
	return false
}

func (settings RoomSettings) Valid() bool {
	return len(settings.Admins) > 0
}

func (room *Room) UpdateSettings(actor UserID, settings RoomSettings) error {
	if !room.IsAdmin(actor) {
		return ErrRoomForbidden
	}
	if room.State == RoomStateFinished {
		return ErrRoomNotConfigurable
	}
	if !settings.Valid() {
		return ErrRoomSettingsInvalid
	}
	room.Settings = settings
	return nil
}

func (room *Room) ShowQRCode(actor UserID) error {
	if !room.IsAdmin(actor) {
		return ErrRoomForbidden
	}
	room.QrCodeVisible = true
	return nil
}

func (room *Room) HideQRCode(actor UserID) error {
	if !room.IsAdmin(actor) {
		return ErrRoomForbidden
	}
	room.QrCodeVisible = false
	return nil
}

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

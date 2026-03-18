package domain

import "time"

type EventStatus int

const (
	EventStatusUnspecified EventStatus = iota
	EventStatusUpcoming
	EventStatusLive
	EventStatusFinished
)

type FootballEvent struct {
	ID           string      `gorm:"column:event_id;type:uuid;primaryKey"`
	HomeTeam     string      `gorm:"column:home_team;type:varchar(255);not null"`
	AwayTeam     string      `gorm:"column:away_team;type:varchar(255);not null"`
	Competition  string      `gorm:"column:competition;type:varchar(255);not null"`
	KickOffTime  time.Time   `gorm:"column:kick_off_time;type:timestamptz;not null"`
	Status       EventStatus `gorm:"column:status;type:smallint;not null;default:0"`
	HomeScore    int32       `gorm:"column:home_score;type:integer;not null;default:0"`
	AwayScore    int32       `gorm:"column:away_score;type:integer;not null;default:0"`
	CreatedAt    time.Time   `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time   `gorm:"column:updated_at;autoUpdateTime"`
}

func (FootballEvent) TableName() string {
	return "football_events"
}

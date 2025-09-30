package models

import (
	"time"

	"github.com/google/uuid"
)

type CrewMember struct {
	ID       string    `json:"id" binding:"required"`
	Name     string    `json:"name" binding:"required"`
	CommID   string    `json:"comm_id" binding:"required,email"`
	Rank     string    `json:"rank" binding:"required"`
	Ship     string    `json:"ship" binding:"required"`
	Sector   string    `json:"sector" binding:"required"`
	Enlisted time.Time `json:"enlisted"`
	Updated  time.Time `json:"updated"`
}

type CreateCrewRequest struct {
	Name   string `json:"name" binding:"required"`
	CommID string `json:"comm_id" binding:"required,email"`
	Rank   string `json:"rank" binding:"required"`
	Ship   string `json:"ship" binding:"required"`
	Sector string `json:"sector" binding:"required"`
}

type UpdateCrewRequest struct {
	Name   string `json:"name" binding:"required"`
	CommID string `json:"comm_id" binding:"required,email"`
	Rank   string `json:"rank" binding:"required"`
	Ship   string `json:"ship" binding:"required"`
	Sector string `json:"sector" binding:"required"`
}

func NewCrewMember(name, commID, rank, ship, sector string) *CrewMember {
	now := DefaultClock.Now()
	return &CrewMember{
		ID:       uuid.New().String(),
		Name:     name,
		CommID:   commID,
		Rank:     rank,
		Ship:     ship,
		Sector:   sector,
		Enlisted: now,
		Updated:  now,
	}
}

func (c *CrewMember) Update(name, commID, rank, ship, sector string) {
	c.Name = name
	c.CommID = commID
	c.Rank = rank
	c.Ship = ship
	c.Sector = sector
	c.Updated = DefaultClock.Now()
}

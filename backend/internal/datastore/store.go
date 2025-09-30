package datastore

import (
	"errors"
	"sync"

	"my-app/internal/models"
)

var (
	ErrCrewNotFound = errors.New("crew member not found")
	ErrCrewExists   = errors.New("crew member with this comm ID already exists")
)

type Store struct {
	crew  map[string]*models.CrewMember
	mutex sync.RWMutex
}

func NewStore() *Store {
	store := &Store{
		crew:  make(map[string]*models.CrewMember),
		mutex: sync.RWMutex{},
	}

	// Add some synthetic space crew data
	store.seedData()

	return store
}

func (s *Store) seedData() {
	syntheticCrew := []*models.CrewMember{
		models.NewCrewMember("Captain Neil Armstrong", "neil.armstrong@starfleet.space", "Captain", "USS Discovery", "Alpha-7"),
		models.NewCrewMember("Commander Buzz Aldrin", "buzz.aldrin@starfleet.space", "Commander", "USS Enterprise", "Beta-3"),
		models.NewCrewMember("Engineer Katherine Johnson", "katherine.johnson@starfleet.space", "Chief Engineer", "USS Voyager", "Gamma-1"),
		models.NewCrewMember("Pilot Sally Ride", "sally.ride@starfleet.space", "Flight Commander", "USS Atlantis", "Delta-5"),
		models.NewCrewMember("Navigator Yuri Gagarin", "yuri.gagarin@starfleet.space", "Navigation Officer", "USS Columbia", "Epsilon-2"),
		models.NewCrewMember("Science Officer Mae Jemison", "mae.jemison@starfleet.space", "Chief Science Officer", "USS Challenger", "Zeta-4"),
		models.NewCrewMember("Medical Officer Alan Shepard", "alan.shepard@starfleet.space", "Chief Medical Officer", "USS Discovery", "Alpha-7"),
		models.NewCrewMember("Communications Officer Valentina Tereshkova", "valentina.tereshkova@starfleet.space", "Communications Chief", "USS Enterprise", "Beta-3"),
		models.NewCrewMember("Security Chief John Glenn", "john.glenn@starfleet.space", "Security Officer", "USS Voyager", "Gamma-1"),
		models.NewCrewMember("Engineer Ellen Ochoa", "ellen.ochoa@starfleet.space", "Systems Engineer", "USS Atlantis", "Delta-5"),
		models.NewCrewMember("Tactical Officer Chris Hadfield", "chris.hadfield@starfleet.space", "Tactical Specialist", "USS Columbia", "Epsilon-2"),
		models.NewCrewMember("Ensign Scott Kelly", "scott.kelly@starfleet.space", "Junior Officer", "USS Challenger", "Zeta-4"),
		models.NewCrewMember("Lieutenant Peggy Whitson", "peggy.whitson@starfleet.space", "Research Specialist", "USS Discovery", "Alpha-7"),
		models.NewCrewMember("Operations Officer Tim Peake", "tim.peake@starfleet.space", "Operations Chief", "USS Enterprise", "Beta-3"),
		models.NewCrewMember("Cadet Sunita Williams", "sunita.williams@starfleet.space", "Trainee Pilot", "USS Voyager", "Gamma-1"),
	}

	for _, crewMember := range syntheticCrew {
		s.crew[crewMember.ID] = crewMember
	}
}

func (s *Store) GetAllCrew() []*models.CrewMember {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	crew := make([]*models.CrewMember, 0, len(s.crew))
	for _, crewMember := range s.crew {
		crew = append(crew, crewMember)
	}

	return crew
}

func (s *Store) GetCrewByID(id string) (*models.CrewMember, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	crewMember, exists := s.crew[id]
	if !exists {
		return nil, ErrCrewNotFound
	}

	return crewMember, nil
}

func (s *Store) CreateCrew(name, commID, rank, ship, sector string) (*models.CrewMember, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check if comm ID already exists
	for _, crewMember := range s.crew {
		if crewMember.CommID == commID {
			return nil, ErrCrewExists
		}
	}

	crewMember := models.NewCrewMember(name, commID, rank, ship, sector)
	s.crew[crewMember.ID] = crewMember

	return crewMember, nil
}

func (s *Store) UpdateCrew(id, name, commID, rank, ship, sector string) (*models.CrewMember, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	crewMember, exists := s.crew[id]
	if !exists {
		return nil, ErrCrewNotFound
	}

	// Check if comm ID already exists on another crew member
	for _, existingCrew := range s.crew {
		if existingCrew.ID != id && existingCrew.CommID == commID {
			return nil, ErrCrewExists
		}
	}

	crewMember.Update(name, commID, rank, ship, sector)

	return crewMember, nil
}

func (s *Store) DeleteCrew(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	_, exists := s.crew[id]
	if !exists {
		return ErrCrewNotFound
	}

	delete(s.crew, id)

	return nil
}

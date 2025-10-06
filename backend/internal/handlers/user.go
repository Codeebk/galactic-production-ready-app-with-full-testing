package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"my-app/internal/datastore"
	"my-app/internal/models"
	"my-app/pkg/middleware"
)

type CrewHandler struct {
	store *datastore.Store
}

func NewCrewHandler(store *datastore.Store) *CrewHandler {
	return &CrewHandler{store: store}
}

func (h *CrewHandler) GetCrew(c *gin.Context) {
	requestID := middleware.GetRequestID(c)
	log.Printf("[%s] Retrieving all crew members", requestID)
	
	crew := h.store.GetAllCrew()
	c.JSON(http.StatusOK, gin.H{
		"data":   crew,
		"count":  len(crew),
		"status": "Active crew members retrieved from starship database",
	})
}

func (h *CrewHandler) GetCrewMember(c *gin.Context) {
	id := c.Param("id")
	requestID := middleware.GetRequestID(c)
	log.Printf("[%s] Retrieving crew member: %s", requestID, id)

	crewMember, err := h.store.GetCrewByID(id)
	if err != nil {
		if err == datastore.ErrCrewNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Crew member not found",
				"message": "The requested crew member does not exist in our database",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "System malfunction",
			"message": "Failed to retrieve crew member from starship database",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   crewMember,
		"status": "Crew member file retrieved successfully",
	})
}

func (h *CrewHandler) CreateCrewMember(c *gin.Context) {
	var req models.CreateCrewRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid recruitment data",
			"message": err.Error(),
		})
		return
	}

	requestID := middleware.GetRequestID(c)
	log.Printf("[%s] Creating crew member: %s", requestID, req.CommID)

	crewMember, err := h.store.CreateCrew(req.Name, req.CommID, req.Rank, req.Ship, req.Sector)
	if err != nil {
		if err == datastore.ErrCrewExists {
			log.Printf("[%s] Crew member already exists: %s", requestID, req.CommID)
			c.JSON(http.StatusConflict, gin.H{
				"error":   "Crew member already enlisted",
				"message": "A crew member with this comm ID already exists in the database",
			})
			return
		}

		log.Printf("[%s] ERROR: Failed to create crew member: %v", requestID, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "System malfunction",
			"message": "Failed to recruit crew member into starfleet database",
		})
		return
	}

	log.Printf("[%s] Successfully created crew member: %s (ID: %s)", requestID, req.CommID, crewMember.ID)
	c.JSON(http.StatusCreated, gin.H{
		"data":    crewMember,
		"message": "Crew member successfully recruited into starfleet",
		"status":  "Welcome to the crew, " + crewMember.Rank + " " + crewMember.Name,
	})
}

func (h *CrewHandler) UpdateCrewMember(c *gin.Context) {
	id := c.Param("id")
	requestID := middleware.GetRequestID(c)
	log.Printf("[%s] Updating crew member: %s", requestID, id)

	var req models.UpdateCrewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid personnel update data",
			"message": err.Error(),
		})
		return
	}

	crewMember, err := h.store.UpdateCrew(id, req.Name, req.CommID, req.Rank, req.Ship, req.Sector)
	if err != nil {
		if err == datastore.ErrCrewNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Crew member not found",
				"message": "The requested crew member does not exist in our database",
			})
			return
		}

		if err == datastore.ErrCrewExists {
			c.JSON(http.StatusConflict, gin.H{
				"error":   "Comm ID already registered",
				"message": "Another crew member with this comm ID already exists",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "System malfunction",
			"message": "Failed to update crew member personnel file",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    crewMember,
		"message": "Personnel file updated successfully",
		"status":  crewMember.Rank + " " + crewMember.Name + " - file synchronized",
	})
}

func (h *CrewHandler) DeleteCrewMember(c *gin.Context) {
	id := c.Param("id")
	requestID := middleware.GetRequestID(c)
	log.Printf("[%s] Deleting crew member: %s", requestID, id)

	err := h.store.DeleteCrew(id)
	if err != nil {
		if err == datastore.ErrCrewNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Crew member not found",
				"message": "The requested crew member does not exist in our database",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "System malfunction",
			"message": "Failed to discharge crew member from starfleet database",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Crew member discharged from service successfully",
		"status":  "Personnel file removed from starfleet database",
	})
}

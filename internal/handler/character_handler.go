package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lucas/go-rest-api/internal/dto"
	"github.com/lucas/go-rest-api/internal/middleware"
	"github.com/lucas/go-rest-api/internal/service"
)

// CharacterHandler gerencia endpoints de personagens
type CharacterHandler struct {
	characterService *service.CharacterService
}

// NewCharacterHandler cria uma nova instância do handler
func NewCharacterHandler(characterService *service.CharacterService) *CharacterHandler {
	return &CharacterHandler{characterService: characterService}
}

// Create godoc
// @Summary Cria novo personagem
// @Tags characters
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateCharacterRequest true "Dados do personagem"
// @Success 201 {object} dto.CharacterResponse
// @Failure 400 {object} map[string]string
// @Router /characters [post]
func (h *CharacterHandler) Create(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
		return
	}

	var req dto.CreateCharacterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.characterService.Create(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetByID godoc
// @Summary Busca personagem por ID
// @Tags characters
// @Produce json
// @Param id path string true "Character ID"
// @Success 200 {object} dto.CharacterResponse
// @Failure 404 {object} map[string]string
// @Router /characters/{id} [get]
func (h *CharacterHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	response, err := h.characterService.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetMyCharacters godoc
// @Summary Lista personagens do usuário autenticado
// @Tags characters
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.CharacterResponse
// @Router /characters/my [get]
func (h *CharacterHandler) GetMyCharacters(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
		return
	}

	characters, err := h.characterService.FindByUserID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, characters)
}

// List godoc
// @Summary Lista todos os personagens (paginado)
// @Tags characters
// @Produce json
// @Param limit query int false "Limite de resultados" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {array} dto.CharacterResponse
// @Router /characters [get]
func (h *CharacterHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	characters, err := h.characterService.List(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, characters)
}

// Update godoc
// @Summary Atualiza personagem
// @Tags characters
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Character ID"
// @Param request body dto.UpdateCharacterRequest true "Dados para atualizar"
// @Success 200 {object} dto.CharacterResponse
// @Failure 400 {object} map[string]string
// @Router /characters/{id} [put]
func (h *CharacterHandler) Update(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req dto.UpdateCharacterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.characterService.Update(c.Request.Context(), id, userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Delete godoc
// @Summary Deleta personagem
// @Tags characters
// @Security BearerAuth
// @Param id path string true "Character ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Router /characters/{id} [delete]
func (h *CharacterHandler) Delete(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := h.characterService.Delete(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

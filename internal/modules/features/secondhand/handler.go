package secondhand

import (
	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/internal/transport/threadfeature"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service  *Service
	verifier identityport.SessionVerifier
	strength identityport.SessionStrengthReader
}

func (h *Handler) SetSessionProof(verifier identityport.SessionVerifier, strength identityport.SessionStrengthReader) {
	h.verifier, h.strength = verifier, strength
}
func (h *Handler) readPrincipal(c *gin.Context) identityport.SessionPrincipalResolver {
	return threadfeature.UserPrincipalResolver(c, h.verifier, h.strength)
}
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}
func (h *Handler) Status(c *gin.Context) {
	response.Success(c, h.service.Status())
}
func (h *Handler) ListPublic(c *gin.Context) {
	threadfeature.ListPublic(c, h.service.ListPublicChecked, writeError)
}
func (h *Handler) GetPublic(c *gin.Context) {
	result, err := h.service.GetForPrincipal(c.Request.Context(), c.Param("id"), nil)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}
func (h *Handler) Create(c *gin.Context) {
	threadfeature.Create(c, h.readPrincipal, h.service.CreateForPrincipal, writeError)
}
func (h *Handler) GetMine(c *gin.Context) {
	threadfeature.GetMine(c, h.readPrincipal, h.service.GetForPrincipal, writeError)
}
func (h *Handler) Update(c *gin.Context) {
	threadfeature.Update(c, h.readPrincipal, h.service.UpdateForPrincipal, writeError)
}
func (h *Handler) UpdateStatus(c *gin.Context) {
	threadfeature.Update(c, h.readPrincipal, h.service.UpdateStatusForPrincipal, writeError)
}
func writeError(c *gin.Context, err error) {
	threadfeature.WriteError(c, err, errorTranslator)
}

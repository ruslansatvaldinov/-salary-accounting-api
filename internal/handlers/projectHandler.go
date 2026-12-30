package handlers

import (
	"context"
	"strconv"

	"finalProject/internal/models"
	"finalProject/internal/responses"
	"finalProject/internal/services"

	"github.com/gofiber/fiber/v2"
)

type ProjectHandler struct {
	projectSvc services.ProjectService
}

func NewProjectHandler(projectSvc services.ProjectService) *ProjectHandler {
	return &ProjectHandler{projectSvc: projectSvc}
}

func (h *ProjectHandler) GetAllProjects(c *fiber.Ctx) error {
	result, err := h.projectSvc.GetAllProjects(context.Background(), c.QueryInt("page", 1), c.QueryInt("limit", 10), c.Query("search"))
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return responses.Success(c, result)
}

func (h *ProjectHandler) GetProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	project, err := h.projectSvc.GetProject(context.Background(), id)
	if err != nil {
		return responses.Error(c, 404, err.Error())
	}
	return responses.Success(c, project)
}

func (h *ProjectHandler) CreateProject(c *fiber.Ctx) error {
	var project models.Project
	if err := c.BodyParser(&project); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	created, err := h.projectSvc.CreateProject(context.Background(), project)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.SuccessStatus(c, fiber.StatusCreated, created)
}

func (h *ProjectHandler) PutProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var project models.Project
	if err := c.BodyParser(&project); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.projectSvc.UpdateProjectPUT(context.Background(), id, project)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *ProjectHandler) PatchProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.projectSvc.UpdateProject(context.Background(), id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *ProjectHandler) DeleteProject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	if err := h.projectSvc.DeleteProject(context.Background(), id); err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}

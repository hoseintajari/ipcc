package role

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"

	"github.com/labstack/echo/v4"
)

func upsert(c echo.Context) error {

	f := new(form)

	if err := c.Bind(f); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Unprocessable),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := f.validate(); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := f.upsertRole(c.Request().Context()); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func list(c echo.Context) error {
	p := web.NewPagination(c)
	search := c.QueryParam("search")

	roles, err := listRole(c.Request().Context(), &p, search)

	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"roles": roles, "pagination": p},
	}.JSON(c)
}

func load(c echo.Context) error {
	id := c.QueryParam("id")

	if err := validator.Validate(id); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	r, err := loadRole(c.Request().Context(), id)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"role": r},
	}.JSON(c)

}

func delete(c echo.Context) error {
	id := c.QueryParam("id")

	if err := validator.Validate(id); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := deleteRole(c.Request().Context(), id); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.DeleteData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func listPermission(c echo.Context) error {
	permissions := getPermission(c.Request().Context())

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"permissions": permissions},
	}.JSON(c)
}

func listAction(c echo.Context) error {
	actions := getAction(c.Request().Context())

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"actions": actions},
	}.JSON(c)
}

func availableUserRoles(c echo.Context) error {
	userID := c.QueryParam("userId")

	if err := validator.Validate(userID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	roles, canHasRoles, err := availableRoles(c.Request().Context(), userID)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}
	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"userRoles": roles, "canHasRoles": canHasRoles},
	}.JSON(c)
}

func assigneeUser(c echo.Context) error {
	userID := c.QueryParam("userId")
	roleID := c.QueryParam("roleId")
	if err := validator.Validate(userID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := validator.Validate(roleID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := assigneeRoleToUser(c.Request().Context(), userID, roleID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func unAssigneeUser(c echo.Context) error {
	userID := c.QueryParam("userId")
	roleID := c.QueryParam("roleId")
	if err := validator.Validate(userID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := validator.Validate(roleID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := unAssigneeFromUser(c.Request().Context(), userID, roleID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.SaveData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

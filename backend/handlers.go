package main

import (
	"cmp"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"
)

// Handlers
func CreateUser(c *echo.Context) error {
	start := time.Now()
	ctx, span := tracer.Start(c.Request().Context(), "creating user")
	defer span.End()

	u, err := bindUser(c)
	if err != nil {
		logger.ErrorContext(ctx, "failed to bind user", 
			slog.String("Error", err.Error()),
		)
		return err
	}
	lock.Lock()
	u.ID = seq
	users[u.ID] = u
	seq++
	lock.Unlock()

	logger.InfoContext(ctx, "User Created",
		slog.String("ID", strconv.Itoa(u.ID)),
		slog.String("name", u.Name),
	)

	userCreatedCounter.Add(ctx, 1)

	createUserDuration.Record(ctx, float64(time.Since(start).Milliseconds()))

	return c.JSON(http.StatusCreated, u)
}

func GetUser(c *echo.Context) error {
	ctx, span := tracer.Start(c.Request().Context(), "getting user")
	defer span.End()

	id, err := userID(c)
	if err != nil {
		logger.ErrorContext(ctx, "failed to extract userID from request")
		return err
	}
	lock.Lock()
	u, ok := users[id]
	lock.Unlock()
	if !ok {
		logger.ErrorContext(ctx, "user not found")
		return echo.NewHTTPError(http.StatusNotFound, "user not found")
	}

	return c.JSON(http.StatusOK, u)
}

func UpdateUser(c *echo.Context) error {
	start := time.Now()
	ctx, span := tracer.Start(c.Request().Context(), "updating user")
	defer span.End()

	id, err := userID(c)
	if err != nil {
		logger.ErrorContext(ctx, "failed to extract user from request")
		return err
	}
	u, err := bindUser(c)
	if err != nil {
		logger.ErrorContext(ctx, "failed to bind user")
		return err
	}
	lock.Lock()
	existing, ok := users[id]
	if ok {
		existing.Name = u.Name
		users[id] = existing
	}
	lock.Unlock()
	if !ok {
		logger.ErrorContext(ctx, "user not found")
		return echo.NewHTTPError(http.StatusNotFound, "user not found")
	}

	updateUserDuration.Record(ctx, float64(time.Since(start).Milliseconds()))

	return c.JSON(http.StatusOK, existing)
}

func DeleteUser(c *echo.Context) error {
	ctx, span := tracer.Start(c.Request().Context(), "deleting user")
	defer span.End()

	id, err := userID(c)
	if err != nil {
		logger.ErrorContext(ctx, "failed user extraction from request")
		return err
	}
	lock.Lock()
	_, ok := users[id]
	delete(users, id)
	lock.Unlock()
	if !ok {
		logger.ErrorContext(ctx, "user not found")
		return echo.NewHTTPError(http.StatusNotFound, "user not found")
	}

	userDeletedCounter.Add(ctx, 1)

	return c.NoContent(http.StatusNoContent)
}

func GetAllUsers(c *echo.Context) error {
	_, span := tracer.Start(c.Request().Context(), "getting all users")
	defer span.End()
	lock.Lock()
	list := make([]user, 0, len(users))
	for _, u := range users {
		list = append(list, u)
	}
	lock.Unlock()
	slices.SortFunc(list, func(a, b user) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return c.JSON(http.StatusOK, list)
}

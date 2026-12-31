package handlers

import (
	"net/http"
	"slices"

	"github.com/kaffeed/bingoscape/app/db"
	"github.com/kaffeed/bingoscape/app/services"
	"github.com/kaffeed/bingoscape/app/views"
	"github.com/labstack/echo/v4"
)

const (
	user_key string = "user_key"
)

type ApiHandler struct {
	BingoService *services.BingoService
	TileService  *services.TileService
	UserService  *services.UserService
}

func NewApiHandler(ts *services.TileService, us *services.UserService, bs *services.BingoService) *ApiHandler {
	return &ApiHandler{
		TileService:  ts,
		UserService:  us,
		BingoService: bs,
	}
}

func (ah *ApiHandler) handleGetBingo(c echo.Context) error {
	var bingoId int32
	err := echo.PathParamsBinder(c).Int32("bingoId", &bingoId).BindError()
	if err != nil {
		return err
	}
	user, ok := c.Get(user_key).(db.Login)
	if !ok {
		return echo.ErrUnauthorized
	}
	if !user.IsManagement {
		visible, err := ah.BingoService.GetBingos(false, user.ID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(visible, func(v db.Bingo) bool { return v.ID == bingoId }) {
			return echo.ErrNotFound
		}
	}

	b, err := ah.BingoService.GetBingo(bingoId)
	if err != nil {
		return err
	}
	tiles, err := ah.TileService.LoadTilesForBingo(b.ID)
	if err != nil {
		return err
	}

	if !user.IsManagement {
		for i := range tiles {
			tiles[i].Submissions = submissionsBy(tiles[i].Submissions, user.ID)
		}
	}

	bv := views.BingoDetailModel{
		Bingo: b,
		Tiles: tiles,
	}

	return c.JSON(http.StatusOK, bv)
}

// submissionsBy keeps only the submissions made by one login. It matches on ID
// because login names are not unique in the database.
func submissionsBy(all views.Submissions, loginID int32) views.Submissions {
	own := views.Submissions{}
	for name, subs := range all {
		for _, s := range subs {
			if s.Submission.LoginID == loginID {
				own[name] = append(own[name], s)
			}
		}
	}
	return own
}

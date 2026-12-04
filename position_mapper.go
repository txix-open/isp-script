package scripts

type PositionMapper interface {
	ExtractError(err error) error
}

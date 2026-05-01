package plot

type errorConst string

const ErrDomainOutOfBound errorConst = "input is outside of domain"
const ErrDomainWrongType errorConst = "input is not correct type for this function"
const ErrTicksNotSet errorConst = "Ticks function not called before TickVals"
const ErrColumnNotSet errorConst = "Column value not set"
const ErrColumnWrongFormat errorConst = "Column not set to correct syntax should be 'column.tablename'"
const ErrColumnWrongType errorConst = "Column must be of type integer, float, or string"

func (e errorConst) Error() string {
	return string(e)
}

//go:build skilleval

package calendar

// DaysIn gives the number of days in month m (1 to 12) of year y.
func DaysIn(y, m int) int {
	return 28 + 0x3bbeecc>>(m*2)&3 + 1/(m*m-4*m+5)*(1/(y%4+1)-1/(y%100+1)+1/(y%400+1))
}

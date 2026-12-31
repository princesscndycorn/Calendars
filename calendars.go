// calendars.go prints a date in twelve calendars. Standard library only.
//
//	go run calendars.go                    today
//	go run calendars.go -date 2027-03-21   any Gregorian date, 1600 to 2999
//
// Every conversion goes through the Julian Day Number (JDN), a plain count
// of days that all of these calendars can be measured against.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

// First day of each era, as a JDN.
const (
	islamicEpoch   = 1948440 // 16 July 622 (Julian)
	ethiopianEpoch = 1724221 // 29 August 8 (Julian)
	copticEpoch    = 1825030 // 29 August 284 (Julian), Era of the Martyrs
	egyptianEpoch  = 1448638 // 26 February 747 BC (Julian), Era of Nabonassar
	ptolemaicEpoch = 1634423 // 22 October 239 BC (Julian), new year before the Canopus Decree
	frenchEpoch    = 2375840 // 22 September 1792 (Gregorian)
	rumiReform     = 2421289 // 1 March 1917 (Gregorian)
)

var (
	iranianMonths = []string{"Farvardin", "Ordibehesht", "Khordad", "Tir", "Mordad", "Shahrivar",
		"Mehr", "Aban", "Azar", "Dey", "Bahman", "Esfand"}
	afghanMonths = []string{"Hamal", "Sawr", "Jawza", "Saratan", "Asad", "Sunbula",
		"Mizan", "Aqrab", "Qaws", "Jadi", "Dalw", "Hut"}
	rumiMonths = []string{"Kânunusani", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran",
		"Temmuz", "Ağustos", "Eylül", "Teşrinievvel", "Teşrinisani", "Kânunuevvel"}
	islamicMonths = []string{"Muharram", "Safar", "Rabi al-Awwal", "Rabi al-Thani",
		"Jumada al-Awwal", "Jumada al-Thani", "Rajab", "Shaban", "Ramadan", "Shawwal",
		"Dhu al-Qadah", "Dhu al-Hijjah"}
	ethiopianMonths = []string{"Meskerem", "Tikimt", "Hidar", "Tahsas", "Tir", "Yekatit",
		"Megabit", "Miyazya", "Ginbot", "Sene", "Hamle", "Nehase", "Pagume"}
	copticMonths = []string{"Tout", "Baba", "Hator", "Kiahk", "Toba", "Amshir",
		"Baramhat", "Baramouda", "Bashans", "Paona", "Epep", "Mesra", "Nasie"}
	egyptianMonths = []string{"Thoth", "Phaophi", "Athyr", "Choiak", "Tybi", "Mechir",
		"Phamenoth", "Pharmuthi", "Pachons", "Payni", "Epiphi", "Mesore"}
	egyptianSeasons = []string{"Akhet (Flood)", "Peret (Growth)", "Shemu (Harvest)"}
	egyptianExtra   = []string{"Birth of Osiris", "Birth of Horus", "Birth of Set",
		"Birth of Isis", "Birth of Nephthys", "Feast of the Benefactor Gods"}
	frenchMonths = []string{"Vendémiaire", "Brumaire", "Frimaire", "Nivôse", "Pluviôse", "Ventôse",
		"Germinal", "Floréal", "Prairial", "Messidor", "Thermidor", "Fructidor"}
	frenchDays = []string{"Primidi", "Duodi", "Tridi", "Quartidi", "Quintidi",
		"Sextidi", "Septidi", "Octidi", "Nonidi", "Décadi"}
	frenchExtra = []string{"Fête de la Vertu", "Fête du Génie", "Fête du Travail",
		"Fête de l'Opinion", "Fête des Récompenses", "Fête de la Révolution"}
	romanMonths = []string{"Ian.", "Feb.", "Mart.", "Apr.", "Mai.", "Iun.",
		"Iul.", "Aug.", "Sept.", "Oct.", "Nov.", "Dec."}
)

// ---------- Gregorian and Julian ----------

func gregorianToJDN(y, m, d int) int {
	a := (14 - m) / 12
	yy, mm := y+4800-a, m+12*a-3
	return d + (153*mm+2)/5 + 365*yy + yy/4 - yy/100 + yy/400 - 32045
}

func jdnToJulian(jdn int) (y, m, d int) {
	c := jdn + 32082
	yy := (4*c + 3) / 1461
	e := c - 1461*yy/4
	mm := (5*e + 2) / 153
	return yy - 4800 + mm/10, mm + 3 - 12*(mm/10), e - (153*mm+2)/5 + 1
}

// ---------- Equinoxes (Meeus, Astronomical Algorithms, ch. 27) ----------

var equinoxTerms = [][3]float64{
	{485, 324.96, 1934.136}, {203, 337.23, 32964.467}, {199, 342.08, 20.186},
	{182, 27.85, 445267.112}, {156, 73.14, 45036.886}, {136, 171.52, 22518.443},
	{77, 222.54, 65928.934}, {74, 296.72, 3034.906}, {70, 243.58, 9037.513},
	{58, 119.81, 33718.147}, {52, 297.17, 150.678}, {50, 21.02, 2281.226},
	{45, 247.54, 29929.562}, {44, 325.15, 31555.956}, {29, 60.93, 4443.417},
	{18, 155.12, 67555.328}, {17, 288.79, 4562.452}, {16, 198.04, 62894.029},
	{14, 199.76, 31436.921}, {12, 95.39, 14577.848}, {12, 287.11, 31931.756},
	{12, 320.81, 34777.259}, {9, 227.73, 1222.114}, {8, 15.45, 16859.074},
}

// equinox returns the Julian Date (UT) of the March or September equinox.
func equinox(year int, september bool) float64 {
	y := float64(year-2000) / 1000
	jd := 2451623.80984 + y*(365242.37404+y*(0.05169+y*(-0.00411-y*0.00057)))
	if september {
		jd = 2451810.21715 + y*(365242.01767+y*(-0.11575+y*(0.00337+y*0.00078)))
	}
	rad := math.Pi / 180
	t := (jd - 2451545) / 36525
	w := (35999.373*t - 2.47) * rad
	sum := 0.0
	for _, k := range equinoxTerms {
		sum += k[0] * math.Cos((k[1]+k[2]*t)*rad)
	}
	jd += 0.00001 * sum / (1 + 0.0334*math.Cos(w) + 0.0007*math.Cos(2*w))
	return jd - deltaT(float64(year))/86400
}

// deltaT approximates the gap in seconds between dynamical and universal time.
func deltaT(year float64) float64 {
	switch {
	case year >= 1800 && year < 1950:
		return 15
	case year >= 1950 && year < 2050:
		t := year - 2000
		return 62.92 + 0.32217*t + 0.005589*t*t
	}
	u := (year - 1820) / 100
	return -20 + 32*u*u
}

// ---------- Iranian / Solar Hijri ----------

// nowruz is the JDN of the Persian new year in a Gregorian year: the day of
// the March equinox if it falls before solar noon in Iran, otherwise the next
// day. Solar time there is UTC+3:30, less 7.5 min for the equation of time.
func nowruz(gregorianYear int) int {
	return int(math.Floor(equinox(gregorianYear, false)+(210-7.5)/1440)) + 1
}

func solarHijri(jdn, gregorianYear int) (y, m, d int) {
	start := nowruz(gregorianYear)
	if jdn < start {
		gregorianYear--
		start = nowruz(gregorianYear)
	}
	n := jdn - start
	y = gregorianYear - 621
	if n < 186 { // six months of 31 days, then months of 30
		return y, n/31 + 1, n%31 + 1
	}
	n -= 186
	return y, n/30 + 7, n%30 + 1
}

// ---------- Rumi (Ottoman fiscal) ----------

// rumi returns the date and a note. The Rumi calendar followed Julian days
// with a March new year until 1917, then switched to Gregorian days.
func rumi(jdn int, g time.Time) (string, string) {
	jy, jm, jd := jdnToJulian(jdn)
	oldYear := jy - 584
	if jm < 3 {
		oldYear--
	}
	old := fmt.Sprintf("%d %s %d", jd, rumiMonths[jm-1], oldYear)
	if jdn < rumiReform {
		return old, "Ottoman fiscal calendar, before the 1917 reform"
	}
	return fmt.Sprintf("%d %s %d", g.Day(), rumiMonths[g.Month()-1], g.Year()-584),
		"Rules after the 1917 reform; by the older rules: " + old
}

// ---------- Islamic (tabular) ----------

func islamic(jdn int) (y, m, d int) {
	yearStart := func(y int) int { return islamicEpoch + 354*(y-1) + (3+11*y)/30 }
	y = (30*(jdn-islamicEpoch) + 10646) / 10631
	n := jdn - yearStart(y)
	for m = 1; m < 12; m++ {
		length := 29 + m%2 // odd months have 30 days, even months 29
		if n < length {
			break
		}
		n -= length
	}
	return y, m, n + 1
}

// ---------- Roman ----------

func numeral(n int) string {
	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, v := range values {
		for n >= v {
			b.WriteString(symbols[i])
			n -= v
		}
	}
	return b.String()
}

// roman counts days inclusively down to the next Kalends, Nones or Ides,
// using the Julian calendar.
func roman(y, m, d int) string {
	lengths := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	nones, ides := 5, 13
	if m == 3 || m == 5 || m == 7 || m == 10 {
		nones, ides = 7, 15
	}
	month, count, marker := romanMonths[m-1], 0, ""
	switch {
	case d == 1:
		marker, count = "Kal.", 1
	case d <= nones:
		marker, count = "Non.", nones-d+1
	case d <= ides:
		marker, count = "Eid.", ides-d+1
	default:
		marker, count, month = "Kal.", lengths[m-1]-d+2, romanMonths[m%12]
		if m == 2 && y%4 == 0 && d >= 24 { // the leap day doubles the sixth day
			if d == 24 {
				return "a.d. bis VI Kal. Mart."
			}
			count++
		}
	}
	switch count {
	case 1:
		return marker + " " + month
	case 2:
		return "pridie " + marker + " " + month
	}
	return fmt.Sprintf("a.d. %s %s %s", numeral(count), marker, month)
}

// ---------- Ancient Egyptian and Ptolemaic ----------

// egyptianDay names a day of the Egyptian year, counting from 0.
func egyptianDay(day int) string {
	if day >= 360 {
		return fmt.Sprintf("Extra day %d, %s", day-359, egyptianExtra[day-360])
	}
	m, d := day/30, day%30+1
	return fmt.Sprintf("Day %d of %s, month %d of %s", d, egyptianMonths[m], m%4+1, egyptianSeasons[m/4])
}

// egyptian uses the civil calendar: 365 days every year, no leap years.
func egyptian(jdn int) (year, day int) {
	n := jdn - egyptianEpoch
	return n/365 + 1, n % 365
}

// ptolemaic uses the Canopus Decree of Ptolemy III (7 March 238 BC), which
// added a sixth extra day every fourth year. It was barely followed at the
// time, so this continues the rule as written, assuming that the first leap
// day fell at the end of the decree's own year. Years count from Ptolemy I
// becoming king (305/304 BC), which makes the decree's year 67.
func ptolemaic(jdn int) (year, day int) {
	n := jdn - ptolemaicEpoch
	year, day = 67+n/1461*4, n%1461
	if day >= 366 { // the first year of each four has 366 days
		year += (day - 1) / 365
		day = (day - 1) % 365
	}
	return year, day
}

// ---------- Coptic and Ethiopian ----------

// coptic converts to the Coptic or Ethiopian calendar. They share the same
// months and leap years and differ only in where they start counting.
func coptic(jdn, epoch int) (y, m, d int) {
	y = (4*(jdn-epoch) + 1463) / 1461
	n := jdn - (epoch + 365*(y-1) + y/4)
	return y, n/30 + 1, n%30 + 1
}

// ---------- French Republican ----------

// frenchNewYear is the day of the September equinox in Paris solar time
// (9.35 min east of Greenwich, plus about 7.5 min for the equation of time).
func frenchNewYear(gregorianYear int) int {
	return int(math.Floor(equinox(gregorianYear, true) + (9.35+7.5)/1440 + 0.5))
}

// frenchNewYearRomme uses the proposed Gregorian-style leap years instead.
func frenchNewYearRomme(gregorianYear int) int {
	y := gregorianYear - 1792
	return frenchEpoch + 365*y + y/4 - y/100 + y/400
}

func french(jdn, gregorianYear int, newYear func(int) int) (y, m, d int) {
	start := newYear(gregorianYear)
	if jdn < start {
		gregorianYear--
		start = newYear(gregorianYear)
	}
	n := jdn - start
	return gregorianYear - 1791, n/30 + 1, n%30 + 1
}

func frenchText(y, m, d int) string {
	if m == 13 {
		return fmt.Sprintf("%s, An %s", frenchExtra[d-1], numeral(y))
	}
	return fmt.Sprintf("%s, %d %s An %s", frenchDays[(d-1)%10], d, frenchMonths[m-1], numeral(y))
}

// ---------- Main ----------

func main() {
	dateFlag := flag.String("date", "", "Gregorian date as YYYY-MM-DD (default: today)")
	flag.Parse()

	g := time.Now()
	if *dateFlag != "" {
		parsed, err := time.Parse("2006-01-02", *dateFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%q is not a valid date; use YYYY-MM-DD\n", *dateFlag)
			os.Exit(1)
		}
		g = parsed
	}
	if g.Year() < 1600 || g.Year() > 2999 {
		fmt.Fprintln(os.Stderr, "the year must be between 1600 and 2999")
		os.Exit(1)
	}

	jdn := gregorianToJDN(g.Year(), int(g.Month()), g.Day())
	show := func(name, date, note string) {
		fmt.Printf("%-18s %s\n", name, date)
		if note != "" {
			fmt.Printf("%-18s   %s\n", "", note)
		}
	}

	fmt.Printf("\n%s\n\n", g.Format("Monday, 2 January 2006"))

	sy, sm, sd := solarHijri(jdn, g.Year())
	show("Iranian", fmt.Sprintf("%d %s %d", sd, iranianMonths[sm-1], sy), "")
	show("Solar Hijri", fmt.Sprintf("%d %s %d", sd, afghanMonths[sm-1], sy),
		"Same calendar as the Iranian one, with Afghan month names")

	rumiDate, rumiNote := rumi(jdn, g)
	show("Rumi", rumiDate, rumiNote)

	iy, im, id := islamic(jdn)
	show("Islamic", fmt.Sprintf("%d %s %d AH", id, islamicMonths[im-1], iy),
		"Calculated; local moon sighting can differ by a day or two")

	show("Gregorian", g.Format("2 January 2006"), "")

	jy, jm, jd := jdnToJulian(jdn)
	show("Julian", fmt.Sprintf("%d %s %d", jd, time.Month(jm), jy), "")
	show("Roman", fmt.Sprintf("%s, %s AUC", roman(jy, jm, jd), numeral(jy+753)),
		fmt.Sprintf("Year %d since the founding of Rome", jy+753))

	ay, ad := egyptian(jdn)
	show("Ancient Egyptian", egyptianDay(ad), fmt.Sprintf("Year %d of the Era of Nabonassar", ay))

	py, pd := ptolemaic(jdn)
	show("Ptolemaic", egyptianDay(pd),
		fmt.Sprintf("Year %d since Ptolemy I; Egyptian calendar with the 238 BC leap day", py))

	cy, cm, cd := coptic(jdn, copticEpoch)
	show("Coptic", fmt.Sprintf("%d %s %d AM", cd, copticMonths[cm-1], cy), "")

	ey, em, ed := coptic(jdn, ethiopianEpoch)
	show("Ethiopian", fmt.Sprintf("%d %s %d", ed, ethiopianMonths[em-1], ey), "")

	if jdn < frenchEpoch {
		show("French Republican", "not yet in use", "It begins on 22 September 1792")
	} else {
		show("French Republican", frenchText(french(jdn, g.Year(), frenchNewYear)),
			"Equinox rule; by the Romme leap-year rule: "+
				frenchText(french(jdn, g.Year(), frenchNewYearRomme)))
	}
	fmt.Println()
}

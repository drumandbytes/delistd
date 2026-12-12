// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package i18n

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// dateLang holds how a language writes a calendar date: twelve month names in
// the form used after a day number, and a layout over {d}, {m} and {y}.
type dateLang struct {
	months [12]string
	layout string
}

func ml(s string) [12]string {
	var a [12]string
	copy(a[:], strings.Fields(strings.ReplaceAll(s, "_", " ")))
	return a
}

var dateLangs = map[string]dateLang{
	"bg":     {ml("януари февруари март април май юни юли август септември октомври ноември декември"), "{d} {m} {y} г."},
	"cs":     {ml("ledna února března dubna května června července srpna září října listopadu prosince"), "{d}. {m} {y}"},
	"da":     {ml("januar februar marts april maj juni juli august september oktober november december"), "{d}. {m} {y}"},
	"de":     {ml("Januar Februar März April Mai Juni Juli August September Oktober November Dezember"), "{d}. {m} {y}"},
	"el":     {ml("Ιανουαρίου Φεβρουαρίου Μαρτίου Απριλίου Μαΐου Ιουνίου Ιουλίου Αυγούστου Σεπτεμβρίου Οκτωβρίου Νοεμβρίου Δεκεμβρίου"), "{d} {m} {y}"},
	"es":     {ml("enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre"), "{d} de {m} de {y}"},
	"et":     {ml("jaanuar veebruar märts aprill mai juuni juuli august september oktoober november detsember"), "{d}. {m} {y}"},
	"fi":     {ml("tammikuuta helmikuuta maaliskuuta huhtikuuta toukokuuta kesäkuuta heinäkuuta elokuuta syyskuuta lokakuuta marraskuuta joulukuuta"), "{d}. {m} {y}"},
	"fr":     {ml("janvier février mars avril mai juin juillet août septembre octobre novembre décembre"), "{d} {m} {y}"},
	"hr":     {ml("siječnja veljače ožujka travnja svibnja lipnja srpnja kolovoza rujna listopada studenoga prosinca"), "{d}. {m} {y}."},
	"hu":     {ml("január február március április május június július augusztus szeptember október november december"), "{y}. {m} {d}."},
	"is":     {ml("janúar febrúar mars apríl maí júní júlí ágúst september október nóvember desember"), "{d}. {m} {y}"},
	"it":     {ml("gennaio febbraio marzo aprile maggio giugno luglio agosto settembre ottobre novembre dicembre"), "{d} {m} {y}"},
	"lt":     {ml("sausio vasario kovo balandžio gegužės birželio liepos rugpjūčio rugsėjo spalio lapkričio gruodžio"), "{y} m. {m} {d} d."},
	"lv":     {ml("janvāris februāris marts aprīlis maijs jūnijs jūlijs augusts septembris oktobris novembris decembris"), "{y}. gada {d}. {m}"},
	"nl":     {ml("januari februari maart april mei juni juli augustus september oktober november december"), "{d} {m} {y}"},
	"no":     {ml("januar februar mars april mai juni juli august september oktober november desember"), "{d}. {m} {y}"},
	"pl":     {ml("stycznia lutego marca kwietnia maja czerwca lipca sierpnia września października listopada grudnia"), "{d} {m} {y}"},
	"pt":     {ml("janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro"), "{d} de {m} de {y}"},
	"ro":     {ml("ianuarie februarie martie aprilie mai iunie iulie august septembrie octombrie noiembrie decembrie"), "{d} {m} {y}"},
	"ru":     {ml("января февраля марта апреля мая июня июля августа сентября октября ноября декабря"), "{d} {m} {y} г."},
	"sk":     {ml("januára februára marca apríla mája júna júla augusta septembra októbra novembra decembra"), "{d}. {m} {y}"},
	"sl":     {ml("januar februar marec april maj junij julij avgust september oktober november december"), "{d}. {m} {y}"},
	"sv":     {ml("januari februari mars april maj juni juli augusti september oktober november december"), "{d} {m} {y}"},
	"ar":     {ml("يناير فبراير مارس أبريل مايو يونيو يوليو أغسطس سبتمبر أكتوبر نوفمبر ديسمبر"), "{d} {m} {y}"},
	"es-419": {ml("enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre"), "{d} de {m} de {y}"},
	"id":     {ml("Januari Februari Maret April Mei Juni Juli Agustus September Oktober November Desember"), "{d} {m} {y}"},
	"ja":     {ml("1月 2月 3月 4月 5月 6月 7月 8月 9月 10月 11月 12月"), "{y}年{m}{d}日"},
	"ko":     {ml("1월 2월 3월 4월 5월 6월 7월 8월 9월 10월 11월 12월"), "{y}년 {m} {d}일"},
	"ms":     {ml("Januari Februari Mac April Mei Jun Julai Ogos September Oktober November Disember"), "{d} {m} {y}"},
	"pt-br":  {ml("janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro"), "{d} de {m} de {y}"},
	"tr":     {ml("Ocak Şubat Mart Nisan Mayıs Haziran Temmuz Ağustos Eylül Ekim Kasım Aralık"), "{d} {m} {y}"},
	"vi":     {ml("1 2 3 4 5 6 7 8 9 10 11 12"), "ngày {d} tháng {m} năm {y}"},
	"zh":     {ml("1月 2月 3月 4月 5月 6月 7月 8月 9月 10月 11月 12月"), "{y}年{m}{d}日"},
}

const monthRe = `(Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|June?|July?|Aug(?:ust)?|Sep(?:tember)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)`

var (
	// "Dec 4, 2026 6:14 PM" and "Dec 4, 2026"
	usDate = regexp.MustCompile(monthRe + ` (\d{1,2}), (\d{4})(?: (\d{1,2}):(\d{2}) (AM|PM))?`)
	// "4 December 2026"
	euDate = regexp.MustCompile(`\b(\d{1,2}) ` + monthRe + ` (\d{4})\b`)
)

func monthIndex(name string) int {
	for i, m := range []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"} {
		if strings.HasPrefix(strings.ToLower(name), m) {
			return i
		}
	}
	return 0
}

func (d dateLang) format(day, month int, year string) string {
	r := strings.NewReplacer("{d}", strconv.Itoa(day), "{m}", d.months[month], "{y}", year)
	return r.Replace(d.layout)
}

// findDates replaces English dates in s with \x01 and returns the localized
// forms in order.
func findDates(lang, s string) (string, []string) {
	d, ok := dateLangs[lang]
	if !ok {
		return s, nil
	}
	var vals []string
	s = usDate.ReplaceAllStringFunc(s, func(m string) string {
		g := usDate.FindStringSubmatch(m)
		day, _ := strconv.Atoi(g[2])
		out := d.format(day, monthIndex(g[1]), g[3])
		if g[4] != "" {
			h, _ := strconv.Atoi(g[4])
			if g[6] == "PM" && h != 12 {
				h += 12
			} else if g[6] == "AM" && h == 12 {
				h = 0
			}
			out += fmt.Sprintf(" %02d:%s", h, g[5])
		}
		vals = append(vals, out)
		return "\x01"
	})
	s = euDate.ReplaceAllStringFunc(s, func(m string) string {
		g := euDate.FindStringSubmatch(m)
		day, _ := strconv.Atoi(g[1])
		vals = append(vals, d.format(day, monthIndex(g[2]), g[3]))
		return "\x01"
	})
	return s, vals
}

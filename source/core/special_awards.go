package main

import "sort"

// Special awards are surprises: they appear nowhere, not even as a locked pin or in a total,
// until they are earned. The goal is the permanent ID of the pin.
var specialAwards = []struct {
	Goal              float64
	Name, Rule, Quote string
}{
	{1, "Platin", "Alle Medaillen im Lebenswerk erreichen.", "Du hast alles erreicht, was ein Drucker und ein Mensch zusammen schaffen können. Mehr Lebenswerk gibt es nicht."},
	{30, "Medaillenjäger Bronze", "30 Medaillen sammeln.", "30 Medaillen. Langsam brauchst du einen Haken mehr an der Wand."},
	{60, "Medaillenjäger Silber", "60 Medaillen sammeln.", "60 Medaillen. Deine Vitrine fragt schon nach einem Anbau."},
	{100, "Medaillenjäger Gold", "100 Medaillen sammeln.", "100 Medaillen. Wer dich sucht, folgt einfach dem Klimpern."},
}

// withSpecials adds the earned special awards to the lifetime collection. They count every medal
// of the collections, but neither each other nor the stages of the shared journey.
func withSpecials(list []Collection) []Collection {
	dates := []int64{}
	lifetime, last, complete := -1, int64(0), true
	for i, c := range list {
		for _, g := range c.Categories {
			for _, p := range g.Pins {
				if p.Date > 0 {
					dates = append(dates, p.Date)
				}
				if c.Year == 0 && g.Key != "secret" {
					lifetime, last = i, max(last, p.Date)
					complete = complete && p.Date > 0
				}
			}
		}
	}
	if lifetime < 0 {
		return list
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i] < dates[j] })
	pins := []Pin{}
	for _, a := range specialAwards {
		p := Pin{Goal: a.Goal, Name: a.Name, Rule: a.Rule}
		if a.Goal == 1 && complete {
			p.Date = last
		} else if n := int(a.Goal); n > 1 && len(dates) >= n {
			p.Date = dates[n-1]
		}
		if p.Date > 0 {
			pins = append(pins, p)
		}
	}
	if len(pins) > 0 {
		c := &list[lifetime]
		c.Categories = append(c.Categories, Category{Key: "special", Title: "Besondere Auszeichnungen", Pins: pins})
		c.Earned += len(pins)
		c.Total += len(pins)
	}
	return list
}

func specialQuote(p Pin) string {
	for _, a := range specialAwards {
		if a.Goal == p.Goal {
			return a.Quote
		}
	}
	return p.Rule
}

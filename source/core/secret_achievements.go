package main

import (
	"encoding/hex"
	"sort"
	"strings"
	"time"
)

// Hidden pins are lifetime awards. Names and conditions are sent to the UI only after completion.
var secretDefinitions = []struct{ Name, Rule string }{
	{"Nachteule", "Einen Druck zwischen 00:00 und 04:59 Uhr erfolgreich abschließen."},
	{"Plastikfabrik", "Drei unterschiedliche Drucker mit zeitlich überlappenden, erfolgreich abgeschlossenen Aufträgen."},
	{"Farbenblind", "Einen erfolgreichen Druck mit mindestens vier erfassten unterschiedlichen Filamentfarben abschließen."},
	{"Spaghetti-Bolognese", "Den ersten fehlgeschlagenen Druck erfassen. Ob es wirklich Spaghetti waren, kann itzStats nicht erkennen."},
	{"Stehaufmännchen", "Nach einem fehlgeschlagenen Druck innerhalb von 24 Stunden einen Druck auf demselben Drucker erfolgreich abschließen."},
	{"Weihnachtswichtel", "Zwischen dem 24. und 26. Dezember einen Druck erfolgreich abschließen."},
	{"Frohes Neues", "Am 1. Januar einen Druck erfolgreich abschließen."},
	{"Wahre Liebe", "Denselben erfassten Modellnamen fünfmal erfolgreich drucken."},
	{"Urgestein", "Mindestens 365 Kalendertage nach dem ersten erfassten erfolgreichen Druck wieder einen Druck erfolgreich abschließen."},
	{"Unbelehrbar", "Drei aufeinanderfolgende fehlgeschlagene Drucke mit demselben Modellnamen auf demselben Drucker erfassen."},
	{"Krümelmonster", "Einen erfolgreichen Druck mit weniger als 1 g Filament abschließen."},
	{"Quickie", "Einen Druck in weniger als zehn Minuten erfolgreich abschließen."},
	{"Déjà-vu", "Dasselbe Modell erfolgreich auf drei verschiedenen Druckern drucken."},
	{"Zeitreisender", "Einen Druck im alten Jahr beginnen und im neuen Jahr erfolgreich abschließen."},
	{"Murphy's Law", "Einen Fehldruck nach mindestens drei erfassten Druckstunden erleben."},
	{"Schichtwechsel", "Innerhalb von fünf Minuten nach einem erfolgreichen Druck den nächsten auf demselben Drucker starten."},
	{"Montagsmodell", "Drei Fehldrucke an einem Montag erfassen."},
	{"Schnapszahl", "Einen Druck erfolgreich abschließen, dessen vom Slicer geschätzte Druckzeit eine Stunde und elf Minuten beträgt (1:11:00 bis 1:11:59)."},
	{"Regenbogen", "Zehn verschiedene Filamentfarben an einem Tag erfolgreich verdrucken."},
	{"Schwarzmaler", "Zehn erfolgreiche Drucke hintereinander ausschließlich mit schwarzem Filament."},
	{"Einmal alles", "Mit fünf verschiedenen Materialtypen erfolgreich gedruckt haben."},
	{"Vitamin Itz", "Einen erfolgreichen Druck eines beliebigen Modells von itzdruckt abschließen."},
	{"Stammkunde", "Fünf unterschiedliche Modelle desselben Designers erfolgreich drucken."},
	{"Schwergewicht", "Bei einem erfolgreichen Druck mindestens 500 g Filament verbrauchen."},
	{"Dreigängemenü", "An einem Tag drei verschiedene Materialtypen erfolgreich verdrucken."},
	{"Läuft bei dir", "25 erfolgreiche reguläre Drucke hintereinander abschließen. Fehldrucke und Testdrucke unterbrechen die Serie."},
	{"Glückspilz", "An einem Freitag, dem 13., einen Druck erfolgreich abschließen."},
	{"Happy Birthday", "Am 20. August einen Druck erfolgreich abschließen (Geburtstag von Itz)."},
	{"Bankrott", "Insgesamt mindestens 1 kg geschätzten Filamentverlust durch Fehldrucke erfassen."},
	{"Die Antwort auf alles", "Einen Druck erfolgreich abschließen, dessen vom Slicer geschätzte Druckzeit 42 Minuten beträgt (42:00 bis 42:59)."},
	{"Düsenkönig", "Am Dreikönigstag, dem 6. Januar, einen Druck erfolgreich abschließen."},
	{"Jeck", "Am Rosenmontag einen Druck erfolgreich abschließen."},
	{"Filamour", "Am Valentinstag einen Druck erfolgreich abschließen."},
	{"Flüstermodus", "Am Karfreitag einen Druck erfolgreich abschließen."},
	{"Ei, Ei, Ei", "Am Ostersonntag einen Druck erfolgreich abschließen."},
	{"Malocher", "Am Tag der Arbeit, dem 1. Mai, einen Druck erfolgreich abschließen."},
	{"Feuer und Flamme", "Am Pfingstsonntag einen Druck erfolgreich abschließen."},
	{"Spielkind", "Am Weltkindertag, dem 20. September, einen Druck erfolgreich abschließen."},
	{"Einheitsbrei", "Am Tag der Deutschen Einheit, dem 3. Oktober, einen Druck erfolgreich abschließen."},
	{"Spukschicht", "An Halloween, dem 31. Oktober, einen Druck erfolgreich abschließen."},
	{"Stiefelfüller", "Am Nikolaustag, dem 6. Dezember, einen Druck erfolgreich abschließen."},
	{"Flexi-Drache", "Am Tag des chinesischen Neujahrsfests einen Druck erfolgreich abschließen."},
	{"Ramadan Kareem", "Zu Beginn des Ramadan einen Druck erfolgreich abschließen."},
	{"Eid Mubarak", "Zum Fest des Fastenbrechens einen Druck erfolgreich abschließen."},
	{"Fest der Gaben", "Zum Opferfest einen Druck erfolgreich abschließen."},
	{"Erleuchtung", "An Diwali einen Druck erfolgreich abschließen."},
	{"Farbrausch", "An Holi einen Druck erfolgreich abschließen."},
	{"Lichterglanz", "Zum Beginn von Chanukka einen Druck erfolgreich abschließen."},
	{"Honigsüß", "Zu Rosch ha-Schana einen Druck erfolgreich abschließen."},
	{"Freiheit", "Zum Beginn von Pessach einen Druck erfolgreich abschließen."},
	{"Tiefenentspannt", "An Vesakh einen Druck erfolgreich abschließen."},
	{"Neuanfang", "An Nowruz, dem 20. oder 21. März, einen Druck erfolgreich abschließen."},
	{"Pascha", "Am orthodoxen Ostersonntag einen Druck erfolgreich abschließen."},
	{"Vollgefressen", "An Thanksgiving einen Druck erfolgreich abschließen."},
	{"Glücksklee", "Am St. Patrick’s Day, dem 17. März, einen Druck erfolgreich abschließen."},
	{"Reingelegt", "Am 1. April einen Druck erfolgreich abschließen."},
	{"Muttersöhnchen", "Am Muttertag einen Druck erfolgreich abschließen."},
	{"Bollerwagen", "An Christi Himmelfahrt einen Druck erfolgreich abschließen."},
	{"Landratte", "Am Sprich-wie-ein-Pirat-Tag, dem 19. September, einen Druck erfolgreich abschließen."},
	{"Weltverbesserer", "Am Earth Day, dem 22. April, einen Druck erfolgreich abschließen."},
	{"Stubentiger", "Am Weltkatzentag, dem 8. August, einen Druck erfolgreich abschließen."},
	{"Gassirunde", "Am Welthundetag, dem 26. August, einen Druck erfolgreich abschließen."},
	{"Koffeinjunkie", "Am Tag des Kaffees, dem 1. Oktober, einen Druck erfolgreich abschließen."},
	{"Pi mal Daumen", "Am Pi-Tag, dem 14. März, einen Druck erfolgreich abschließen."},
	{"Heimspiel", "Am Tag des 3D-Drucks, dem 3. Dezember, einen Druck erfolgreich abschließen."},
	{"Kontostand", "Am Black Friday einen Druck erfolgreich abschließen."},
	{"Resteverwertung", "An Silvester, dem 31. Dezember, einen Druck erfolgreich abschließen."},
	{"Herzstillstand", "Einen Fehldruck nach mindestens zehn erfassten Druckstunden und mindestens 95 % Fortschritt erleben."},
	{"Dickschädel", "Ein Modell erfolgreich drucken, das davor fünfmal hintereinander fehlgeschlagen ist."},
	{"Kellerkind", "An 30 verschiedenen Tagen zwischen 00:00 und 04:59 Uhr einen Druck erfolgreich abschließen."},
	{"Biorhythmus kaputt", "In jeder der 24 Stunden des Tages schon einmal einen Druck erfolgreich abgeschlossen haben."},
	{"Goldwaage", "Einen Druck mit genau 100 g Filament erfolgreich abschließen (auf ein Zehntel Gramm gerundet)."},
	{"Geisterstunde", "Einen Druck genau um Mitternacht erfolgreich abschließen (00:00 bis 00:00:59 Uhr)."},
	{"Unfehlbar", "100 erfolgreiche reguläre Drucke hintereinander abschließen. Fehldrucke und Testdrucke unterbrechen die Serie."},
	{"Akkordarbeit", "An einem Tag 20 Drucke auf demselben Drucker erfolgreich abschließen."},
	{"Fass ohne Boden", "Bei einem einzigen erfolgreichen Druck mindestens 1 kg Filament verbrauchen."},
	{"Sammelwahn", "Insgesamt 50 verschiedene Filamentfarben erfolgreich verdrucken."},
	{"Serientäter", "Dasselbe Modell 50 Mal erfolgreich drucken."},
	{"Totgesagt", "Einen Drucker nach mindestens 90 Tagen Pause wieder erfolgreich drucken lassen."},
	{"Schaltjahreskind", "Am 29. Februar einen Druck erfolgreich abschließen."},
	{"Feiertagszuschlag", "Alle 37 Festtagsmedaillen und dazu den 29. Februar gesammelt haben."},
}
var secretQuotes = [][]string{
	{"Andere zählen Schafe. Du zählst Schichten.", "Nachts um drei noch drucken. Ganz normales Verhalten.", "Schlaf ist was für Leute ohne 3D-Drucker.", "Dein Drucker hat offenbar andere Öffnungszeiten als du."},
	{"Drei Drucker gleichzeitig. Gewerbe schon angemeldet?", "Das ist kein Hobbyraum mehr. Das ist ein Produktionsstandort.", "Deine Stromrechnung hat gerade kurz geweint.", "Made in Germany. Direkt aus deinem bescheuerten Hobbyzimmer."},
	{"Vier Farben in einem Druck. Dezent ist anders.", "Dein Drucker hat einen Regenbogen gefressen.", "Hauptsache bunt. Was der Spaß kostet, ignorieren wir einfach.", "Farblehre? Scheiß drauf. Rein damit."},
	{"Italienische Küche beherrscht dein Drucker schon mal.", "Das sollte eigentlich kein Nest werden.", "Herzlichen Glückwunsch zum teuersten Teller Nudeln der Woche.", "Moderne Kunst. Einfach behaupten, das sollte so sein."},
	{"Hinfallen, Druckbett reinigen, weitermachen.", "Na also. Geht doch, du Sack!", "Erst die Katastrophe, dann das Meisterwerk.", "Dein Drucker hat sich entschuldigt. Auf seine Art."},
	{"Selbst an Weihnachten lässt du die Kiste nicht in Ruhe.", "Stille Nacht? Nicht mit deinen Lüftern.", "Der Weihnachtsmann hat Konkurrenz bekommen.", "Bescherung ist, wenn die erste Schicht hält."},
	{"Neues Jahr, dieselbe Filamentsucht.", "Gute Vorsätze? Mehr Drucker zählen auch.", "Andere haben einen Kater. Du hast einen fertigen Druck.", "365 neue Chancen, unnötigen Scheiß zu drucken."},
	{"Du hast wirklich eine sehr innige Beziehung zu diesem Modell.", "Andere sammeln Briefmarken. Du druckst immer wieder dasselbe.", "Wie viele davon brauchst du eigentlich noch?", "Manche Dinge kann man offensichtlich nicht oft genug drucken."},
	{"Ein Jahr dabei und immer noch nicht vernünftig geworden.", "Damals hattest du bestimmt auch noch Platz in der Wohnung.", "Aus einem kleinen Hobby wurde ein logistisches Problem.", "Ein Jahr Plastik, Leidenschaft und fragwürdige Kaufentscheidungen."},
	{"Dreimal gescheitert. Aber diesmal klappt's bestimmt.", "Lernfähigkeit ist offenbar optional.", "Hartnäckigkeit oder Wahnsinn? Die Grenzen verschwimmen.", "Du bist nicht dumm. Du bist nur verdammt optimistisch."},
	{"Dafür hast du den Drucker angemacht? Respekt.", "Selbst die Purge Line wiegt gefühlt mehr.", "Ein Gramm Filament war dir offenbar schon zu viel.", "Das Teil ist fertig. Jetzt musst du es nur noch wiederfinden."},
	{"Kaum angefangen, schon wieder fertig. Keine weiteren Fragen.", "So schnell kann ich nicht mal den Slicer öffnen.", "Kurz und schmerzlos. Kann dein Drucker also doch.", "Hat sich das Einschalten überhaupt gelohnt?"},
	{"Drei Drucker, ein Modell. Kreativitätsbudget aufgebraucht.", "Der dritte Drucker wollte auch mal ran.", "Einmal hätte vermutlich auch gereicht.", "Du hast das mit der Vielfalt irgendwie falsch verstanden."},
	{"Du hast letztes Jahr angefangen. Hat sich gezogen.", "Andere böllern. Dein Drucker schichtet.", "Ein Druck, zwei Jahre. Klingt beeindruckender, als es ist.", "Dein Drucker hatte offenbar keine Betriebsferien."},
	{"Das einzig Stabile an diesem Druck war deine Hoffnung.", "Stundenlang gearbeitet. Direkt für die Tonne.", "Wenigstens war das Filament nicht arbeitslos.", "Und genau deshalb darf man sich nie zu früh freuen."},
	{"Fünf Minuten Pause? Die Gewerkschaft möchte mit dir sprechen.", "Drucker frei? Nicht mit dir.", "Kaum ist das Bett leer, kommt der nächste Blödsinn drauf.", "Feierabend ist nur ein Gerücht."},
	{"Drei Fehldrucke. Und die Woche hat gerade erst angefangen.", "Wenn der Montag ein Filament wäre, wäre er feucht.", "Montag. Selbst dein Drucker hat keinen Bock.", "Du hättest einfach im Bett bleiben sollen."},
	{"Dein Slicer wollte wohl einen ausgeben.", "Endlich mal eine Zahl, über die du dich freuen kannst.", "Dein Drucker hat mehr Timing als du.", "Nicht geplant. Einfach nur schön bescheuert."},
	{"Dein Filamentregal hat Konfetti gemacht.", "Einmal durch die Farbpalette, bitte. Die Rechnung ignorieren wir.", "Dezent ist heute ausgefallen.", "Dein Drucker hat heute mehr Farben gesehen als dein Kleiderschrank."},
	{"Du hast alle Farben gekauft, um dann doch Schwarz zu drucken.", "Dunkelmodus jetzt auch im Filamentregal.", "Schwarz ist keine Phase. Das ist deine gesamte Farbberatung.", "Henry Ford wäre stolz auf dich."},
	{"Du bestellst Filament offenbar nach dem Alphabet.", "Einmal die Speisekarte rauf und runter, bitte.", "Dein Drucker ist Allesfresser. Genau wie du.", "Andere haben einen Weinkeller. Du hast ein Filamentlager."},
	{"Ein Itz-Modell gedruckt. Jetzt bist du offiziell Teil des Problems.", "Du gibst mir Reichweite und ich dir Platzprobleme. Fairer Deal.", "Na endlich. Hat ja gedauert, bis du was Vernünftiges druckst.", "Du hast guten Geschmack. Sag ich jetzt einfach mal ganz unbescheiden."},
	{"Fünf Modelle. Willst du den Designer heiraten oder was?", "Dein Lieblingsdesigner schuldet dir langsam einen Döner.", "Das ist keine Fanliebe mehr. Das grenzt an Stalking.", "Sag mal, ist deine Download-Taste festgeklemmt?"},
	{"Ein halbes Kilo Kunststoff. Was zum Teufel hast du da gedruckt?", "Die Spule hat sämtliche Lebensenergie verloren.", "Bitte sag mir, dass das Ding nicht nur im Schrank verstaubt.", "Das Teil braucht wahrscheinlich einen eigenen Stellplatz."},
	{"Drei Materialien. Heute hat der Extruder richtig einen reingelangt.", "Chefkoch, dein Menü besteht aus geschmolzenem Kunststoff.", "Hat dein Hotend überhaupt noch Platz für Nachtisch?", "Dein Filamentregal ist offenbar als Buffet gedacht."},
	{"25 Drucke ohne Fehlschlag. Hast du heimlich den Druckergott bestochen?", "Geht doch, du Sack! Und jetzt bloß nichts anfassen.", "Selbst dein Drucker ist überrascht, dass du es nicht verkackt hast.", "Bitte einmal kalibrieren. Dein Ego, nicht den Drucker."},
	{"Freitag der 13. und alles hält. Das ist schon fast Hexerei.", "Murphy war heute offenbar im Urlaub.", "Geh einen Lottoschein kaufen. Jetzt sofort.", "Glück gehabt. Dein Druckbett hat den Kalender nicht gelesen."},
	{"Itz hat Geburtstag. Wo bleibt meine verdammte Torte?", "Du hast mir tatsächlich etwas gedruckt. Ich tu einfach so, als wäre es für mich.", "Ein Geschenk hätte es auch getan. Meine Adresse kriegst du trotzdem nicht.", "Herzlichen Glückwunsch an mich. Du bekommst den Pin, ich die Falten."},
	{"Ein Kilo für die Tonne. Deine Müllabfuhr schickt dir bald eine Dankeskarte.", "Du hast gerade eine komplette Rolle Lehrgeld bezahlt.", "Dein Filament hat sich für eine Karriere als Sondermüll entschieden.", "Finanzielle Fehlentscheidungen lassen sich offenbar auch in Schichten aufbauen."},
	{"42 Minuten. Dein Slicer ist philosophisch weiter als du.", "Das Universum hat gesprochen. Bitte nicht neu slicen.", "Pack dein Handtuch ein. Wir sind hier fertig.", "Der Sinn des Lebens steht offenbar im G-Code. Na dann."},
	{"Drei Könige, ein Stern. Und du bringst Plastik.", "Gold, Weihrauch und PLA. Passt schon.", "Eine Krone hast du jetzt. Das Volk druckst du dir selbst.", "Majestät, die Düse ist auf Temperatur."},
	{"Alaaf, Helau und Düse frei!", "Andere werfen Kamelle. Du wirfst Stützmaterial.", "Dein Drucker hat heute als Einziger gearbeitet. Jeder Jeck ist anders.", "Ein Kostüm brauchst du nicht. Du bist auch so bekloppt genug."},
	{"Rosen verwelken. PLA nur in der Sonne.", "Andere gehen essen. Du hast ein Date mit dem Heizbett.", "Liebe geht durch den Extruder.", "Wenn das Geschenk selbst gedruckt ist, war es wenigstens nicht von der Tankstelle."},
	{"Ganz still war es bei dir heute nicht.", "Selbst leise gedruckt ist immer noch gedruckt.", "Ein stiller Tag. Nur dein Lüfter wusste nichts davon.", "Psst. Die erste Schicht hält gerade."},
	{"Andere suchen Eier. Du druckst dir einfach welche.", "Der Osterhase fragt, ob du noch Aushilfen brauchst.", "Ein Ei ohne Stützen. Das ist die wahre Osterbotschaft.", "Versteck den Druck gut. Sonst fragt wieder jemand, wofür der ist."},
	{"Tag der Arbeit. Dein Drucker hat das leider wörtlich genommen.", "Alle haben frei. Nur einer schuftet, und du bist es nicht.", "Die Druckergewerkschaft kennt jetzt deine Adresse.", "Feiertagszulage? Gibt es als Tropfen Öl auf die Achse."},
	{"Feuer und Flamme fürs Hobby. Bitte nur im übertragenen Sinn.", "Begeisterung bei 220 Grad.", "Andere fahren an Pfingsten weg. Du fährst die Düse hoch.", "So viel Leidenschaft für ein bisschen Kunststoff. Respekt."},
	{"Erwachsen werden? Nur wenn es eine Druckdatei dafür gibt.", "Für die Kinder gedruckt. Na klar. Und wer spielt damit?", "Im Herzen sechs, im Filamentregal sechzig.", "Spielzeug kaufen ist langweilig. Spielzeug drucken ist eine Ausrede."},
	{"Einigkeit und Recht und Haftung.", "Zusammengewachsen, was zusammengehört. Vor allem Schicht für Schicht.", "Ost, West, egal. Hauptsache, das Bett ist gerade.", "Geteilt wird heute nur das Modell, das nicht aufs Druckbett passt."},
	{"Süßes oder Stringing?", "Das Gruseligste heute ist dein Filamentverbrauch.", "Da spukt es im Druckraum. Ach nein, das ist nur der Lüfter.", "Der Kürbis ist hohl. Deine Ausreden auch."},
	{"Stiefel raus, Plastik rein.", "Warst du brav? Dein Filamentkonto sagt etwas anderes.", "Der Nikolaus bringt Nüsse. Du bringst Kleinteile.", "Die Rute hast du dir bestimmt gleich mitgedruckt."},
	{"Beweglich, bunt und völlig überflüssig. Genau dein Ding.", "Noch ein Drache. Der Schrank hat bald eine eigene Mythologie.", "Andere lassen ihn tanzen. Du lässt ihn vom Druckbett ploppen.", "Glück, Wohlstand und ein Gelenk, das schon wieder klemmt."},
	{"Ein Monat der Besinnung. Dein Drucker übt noch.", "Geduld ist eine Tugend. Du hast sie beim Drucken gelernt.", "Der Mond ist schmal, die erste Schicht auch.", "Verzicht beginnt im Kleinen. Zum Beispiel bei der nächsten Spule."},
	{"Zeit zum Feiern. Und dein Drucker hat etwas beigetragen.", "Selbst gemacht schenkt sich am schönsten. Auch aus PLA.", "Heute wird geteilt. Nein, nicht das Modell im Slicer.", "Ein Festtag mit frischem Druck. Besser wird es nicht."},
	{"Teilen macht Freude. Fang doch mit deinem Filamentvorrat an.", "Eine Gabe frisch vom Druckbett. Noch warm.", "Verschenken macht glücklich. Und im Regal ist endlich wieder Platz.", "Endlich ein guter Grund, etwas wegzuschenken."},
	{"Das Licht siegt. Und die LED im Drucker hilft mit.", "Dir ist ein Licht aufgegangen. Es war die Druckraumbeleuchtung.", "Helligkeit überall. Nur in der Abstellkammer voller Drucke nicht.", "Ein kleines Licht, ein großer Stolz und ein fertiger Druck."},
	{"Bunt, laut und überall Reste. Klingt nach deinem Druckraum.", "Farbe muss ins Leben. Das Filamentregal nickt.", "Andere werfen Farbpulver. Du wechselst die Spule.", "Heute ist Grau ausverkauft. Endlich."},
	{"Jeden Abend ein Licht mehr. Dein Drucker leuchtet einfach durch.", "Ein kleines Licht reicht länger, als man denkt. Deine Spule leider nicht.", "Heute glänzt mehr als nur Silk-PLA.", "Wunder gibt es. Die erste Schicht hielt sofort."},
	{"Auf ein süßes neues Jahr. Und auf saubere Schichten.", "Apfel, Honig, fertiger Druck. Guter Start.", "Klebrig darf heute nur der Honig sein. Nicht die Düse.", "Neues Jahr, neue Vorsätze, dasselbe Filamentregal."},
	{"Freiheit ist, wenn sich der Druck von selbst vom Bett löst.", "Aufbruch ins Neue. Die Stützen dürfen zurückbleiben.", "Ein Fest der Freiheit. Dein Drucker hätte auch gern eine Stunde.", "Der Weg war lang. Dein Druck auch."},
	{"Einatmen. Ausatmen. Nicht in die Kamera schauen.", "Innere Ruhe ist, wenn du beim ersten Layer wegschaust.", "Loslassen lernen. Das Druckbett macht es dir vor.", "Alles ist vergänglich. Besonders die Spule."},
	{"Frühling. Alles wächst, vor allem dein Filamentvorrat.", "Neuer Tag, neuer Druck, alte Gewohnheiten.", "Frühjahrsputz fängt beim Druckbett an.", "Alles auf Anfang. Die Düse ist schon warm."},
	{"Zweimal Ostern im Jahr. Das nennst du einen Plan.", "Rote Eier haben Tradition. Rotes PLA bei dir auch.", "Das Ei bleibt heute ganz. Anders als mancher Druck.", "Ein Festtag, ein Ei, ein sauberer Druck."},
	{"Der Truthahn ist satt gefüllt. Dein Infill zum Glück nicht.", "Danke, liebe Düse, dass du nicht verstopft bist.", "Noch ein Nachschlag? Der Extruder nimmt immer einen.", "Platz im Magen: null. Platz im Regal: auch null."},
	{"Das Glück der Iren hat heute dein Druckbett besucht.", "Grün ist die Hoffnung. Und das Filament, das weg musste.", "Drei Blätter reichen. Der Druck hat auch so gehalten.", "Am Ende des Regenbogens steht eine leere Spule."},
	{"Alle Medaillen einfach so geschenkt. Das hast du wirklich geglaubt.", "Eine Medaille fürs Reinfallen. Die hast du dir ehrlich verdient.", "Andere lesen das Kleingedruckte. Du drückst sofort drauf.", "April, April. Der Druck war echt, der Rest gelogen."},
	{"Mama freut sich. Sie weiß nur nicht, was es ist.", "Blumen wären auch gegangen. Aber die kann man nicht slicen.", "Selbst gemacht, wie früher. Nur ohne Kleber im Haar.", "Sie stellt es hin. Nicht, weil es schön ist. Sondern weil es von dir ist."},
	{"Der Wagen rollt, der Drucker läuft, der Rest schwankt.", "Andere ziehen Bier durch den Wald. Du ziehst Filament durch die Düse.", "Prost. Auf alle Väter und alle, die Halterungen für sie drucken.", "Flaschenöffner gedruckt. Der Tag ist gerettet."},
	{"Arrr! Die Beute ist aus Plastik.", "Alle Mann ans Druckbett!", "Schatzkarte gefunden. Sie führt zum Filamentshop.", "Seekrank vom Zuschauen? Das ist nur die Y-Achse."},
	{"Die Welt gerettet. Mit einer Ersatzteilhalterung.", "Reparieren statt wegwerfen. Ausnahmsweise hast du recht.", "Mutter Erde schaut dich an. Und dann deine Abfallkiste.", "Aus Mais gemacht. Das Gewissen ist trotzdem nicht ganz rein."},
	{"Die Katze hat den Druck inspiziert. Er ist jetzt ihrer.", "Warmes Druckbett, warme Katze. Klassischer Interessenkonflikt.", "Gedruckt für die Katze. Sie nimmt den Karton der Spule.", "Sieben Leben. Dein Drucker hat schon fünf verbraucht."},
	{"Sitz. Platz. Haftung.", "Der Hund wartet an der Tür. Du wartest auf 98 Prozent.", "Wer ist ein guter Drucker? Ja, du bist ein guter Drucker!", "Stöckchen geholt. Gedruckt hat es eine halbe Stunde gedauert."},
	{"Erst Kaffee, dann Kalibrieren.", "Du läufst auf Koffein. Dein Drucker auf deinen Nerven.", "Schwarz wie das Filament und genauso teuer.", "Noch eine Tasse, dann ist die erste Schicht durch."},
	{"3,14159 und dann wurde es dir zu anstrengend.", "Passt, wackelt und hat Luft. Mathematisch bewiesen.", "Der Kreis ist rund. Auf deinem Drucker jedenfalls fast.", "Gemessen wird später. Erst mal drucken."},
	{"Dein Feiertag. Endlich versteht dich jemand.", "Der einzige Tag im Jahr, an dem dein Hobby normal ist.", "Heimvorteil genutzt. Das Druckbett hat getobt.", "Andere feiern Geburtstag. Du feierst Schichten."},
	{"Du hast 40 Prozent gespart und 200 Euro ausgegeben.", "Gedruckt statt gekauft. Und danach trotzdem gekauft.", "Dein Konto ist jetzt so schwarz wie dein Filament. Nur andersrum.", "Zehn Spulen im Angebot. Das war quasi Notwehr."},
	{"Das Jahr ist leer, die Spule auch.", "Die letzten Meter sind verdruckt. Guten Rutsch!", "Andere zählen Sekunden. Du zählst Restgramm.", "Kein Feuerwerk. Nur ein sauberer letzter Layer."},
	{"Bei 95 Prozent. So was macht man doch nicht.", "Zehn Stunden Hoffnung, eine Sekunde Stille.", "Fast fertig ist auch nur ein anderes Wort für Müll.", "Bitte Abstand halten. Hier trauert jemand um eine halbe Spule."},
	{"Fünfmal gescheitert, beim sechsten Mal geklappt. Du sturer Hund.", "Der Klügere gibt nach. Du nicht.", "Das Modell hat irgendwann einfach aufgegeben.", "Mit dem Kopf durch die Wand. Die Wand war aus PLA."},
	{"Tageslicht? Hab ich mal von gelesen.", "30 Nächte durchgedruckt. Der Hausarzt möchte kurz reden.", "Du kennst den Lüfter besser als den Nachbarn.", "Wenn andere aufstehen, holst du gerade den Druck vom Bett."},
	{"Einmal rund um die Uhr. Dein Schlaf ist jetzt nur noch eine Empfehlung.", "24 Stunden, 24 Ausreden.", "Deine innere Uhr wurde durch einen Extruder ersetzt.", "Morgens, mittags, nachts. Dein Drucker kennt kein Wochenende."},
	{"Genau 100 Gramm. Das war Absicht, oder? Oder?", "Punktlandung. Der Apotheker ist neidisch.", "Du legst wirklich jedes Gramm auf die Waage.", "Darf es ein bisschen mehr sein? Nein. Auf gar keinen Fall."},
	{"Schlag Mitternacht fertig. Langsam wird es unheimlich.", "Das Druckbett knackt. Es ist nur das Abkühlen. Hoffentlich.", "Um Mitternacht kommen die Geister. Oder der fertige Druck.", "Timing des Grauens. Auf die Minute."},
	{"100 am Stück. Jetzt wirst du richtig unausstehlich.", "Nicht ein einziger Fehldruck. Wen hast du bestochen?", "Dein Drucker ist perfekt. Du hattest einfach Glück mit ihm.", "Hundertmal gut gegangen. Der nächste wird spannend."},
	{"20 Drucke an einem Tag. Der Betriebsrat ist alarmiert.", "Das Druckbett hatte nicht mal Zeit zum Abkühlen.", "Fließband in der Abstellkammer. Henry Ford weint vor Glück.", "Ein Drucker, 20 Drucke und deine Finger riechen nach PLA."},
	{"Ein Kilo für ein einziges Teil. Hast du ein Boot gedruckt?", "Eine ganze Spule in einem Rutsch. Prost!", "Infill 100 Prozent, Vernunft null.", "Das Ding trägt man nicht. Das Ding verlegt man."},
	{"50 Farben. Und die passende fehlt trotzdem.", "Dein Filamentregal braucht langsam eine Farbkarte.", "Du sammelst keine Farben. Die Farben sammeln dich.", "Das sind doch alles verschiedene Weißtöne, du verstehst das nicht."},
	{"50 Mal dasselbe Modell. Die Polizei nennt das ein Muster.", "Der Täter kehrt immer zur selben Druckdatei zurück.", "Du verkaufst die doch. Oder? Bitte sag ja.", "Beim fünfzigsten Mal war es keine Absicht mehr. Es war ein Zwang."},
	{"Totgesagte drucken länger.", "90 Tage Stille. Und dann steht das Ding einfach wieder auf.", "Den Staub hätte man vorher abwischen können.", "Er lebt! Und er hat Fragen, wo du warst."},
	{"Den Tag gibt es nur alle vier Jahre. Und du stehst am Drucker.", "Ein geschenkter Tag. Natürlich geht er fürs Drucken drauf.", "Die nächste Chance kommt in vier Jahren. Du hast geliefert.", "Der 29. Februar. Der Kalender hat Resteverwertung betrieben."},
	{"Jeden Feiertag gedruckt. Deine Familie erkennt dich nur noch am Lüftergeräusch.", "Der Zuschlag wird ausgezahlt. In Filament.", "Urlaub kennst du nur noch aus dem Kalender.", "Alle Festtage durch. Sogar der 29. Februar hat sich ergeben."},
}

// Retired ID 4 remains reserved; existing notification identities never move.
var secretIDs = []int{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31,
	32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57,
	58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82}

// Exact times count by the slicer estimate, recorded times are not precise enough for that.
// Until this day the recorded time counts as well, so that nobody loses a pin already earned.
var slicerTimeOnly = time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC).Unix()

func secretAwards(jobs []Job, now time.Time) Category {
	c := Category{Key: "secret", Title: "Geheime Medaillen", Unit: "Pin"}
	for i := range secretDefinitions {
		c.Pins = append(c.Pins, Pin{Goal: float64(secretIDs[i])})
	}
	unlock := func(id int, at int64) {
		i := -1
		for k, v := range secretIDs {
			if v == id {
				i = k
				break
			}
		}
		if i < 0 {
			return
		}
		p := &c.Pins[i]
		if at <= 0 || at > now.Unix() || (p.Date != 0 && p.Date <= at) {
			return
		}
		p.Date, p.Value, p.Name, p.Rule = at, 1, secretDefinitions[i].Name, secretDefinitions[i].Rule
	}
	sortJobs := append([]Job(nil), jobs...)
	sort.SliceStable(sortJobs, func(i, j int) bool { return sortJobs[i].Last < sortJobs[j].Last })
	lastFailure := map[string]int64{}
	modelSuccess := map[string]int{}
	failedRuns := map[string]int{}
	var firstDay int64
	haveFirst := false
	type event struct {
		at, end int64
		serial  string
		start   bool
		id      int
	}
	events := []event{}
	lastSuccess := map[string]int64{}
	modelPrinters := map[string]map[string]bool{}
	mondayFailures := map[int64]int{}
	dayColors := map[int64]map[string]bool{}
	materialTypes := map[string]bool{}
	blackRun := 0
	for i, j := range sortJobs {
		if j.Last <= 0 || j.Last > now.Unix() {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(j.Name))
		if name == "" {
			name = strings.ToLower(strings.TrimSpace(j.File))
		}
		key := j.SN + "\x00" + name
		when := time.Unix(j.Last, 0).In(now.Location())
		// Only fully observed, chronologically consistent timing can earn precision pins.
		timed := !j.Partial && j.Start > 0 && j.Last >= j.Start && j.Seconds > 0 && j.Seconds <= j.Last-j.Start+120 && j.Plausibility != "review" && j.Plausibility != "excluded"
		if j.SN != "" && j.Start > 0 && j.Start <= j.Last && (active(j.State) || j.State == "FINISH" || j.State == "FAILED") {
			if prev := lastSuccess[j.SN]; prev > 0 && j.Start >= prev && j.Start-prev <= 300 {
				unlock(17, j.Start)
			}
			// Consume the immediately preceding successful job exactly once.
			delete(lastSuccess, j.SN)
		}
		if j.State == "FAILED" {
			blackRun = 0
			unlock(5, j.Last)
			if timed && j.Seconds >= 3*3600 {
				unlock(16, j.Last)
			}
			if when.Weekday() == time.Monday {
				d := day(when)
				mondayFailures[d]++
				if mondayFailures[d] >= 3 {
					unlock(18, j.Last)
				}
			}
			if j.SN != "" {
				lastFailure[j.SN] = j.Last
				if name != "" {
					failedRuns[key]++
					if failedRuns[key] >= 3 {
						unlock(11, j.Last)
					}
				}
			}
			continue
		}
		if j.State != "FINISH" {
			continue
		}
		if j.SN != "" {
			lastSuccess[j.SN] = j.Last
		}
		if j.Plausibility != "review" && j.Plausibility != "excluded" {
			grams := 0.0
			knownWeight := len(j.Parts) > 0
			onlyBlack := len(j.Parts) > 0
			for _, part := range j.Parts {
				if part.Grams <= 0 {
					knownWeight = false
				}
				grams += part.Grams
				color := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(part.Color), "#"))
				if len(color) == 8 {
					color = color[:6]
				}
				if color != "000000" || (part.Grams <= 0 && part.Meters <= 0) {
					onlyBlack = false
				}
				typ := strings.ToLower(strings.TrimSpace(part.Type))
				if (part.Grams > 0 || part.Meters > 0) && typ != "" && typ != "g-code" && !strings.Contains(typ, "unbekannt") && !strings.Contains(typ, "gemischt") && typ != "unknown" {
					materialTypes[typ] = true
				}
			}
			if knownWeight && grams > 0 && grams < 1 {
				unlock(12, j.Last)
			}
			if timed && j.Seconds < 600 {
				unlock(13, j.Last)
			}
			if name != "" && name != "druckauftrag" && j.SN != "" {
				if modelPrinters[name] == nil {
					modelPrinters[name] = map[string]bool{}
				}
				modelPrinters[name][j.SN] = true
				if len(modelPrinters[name]) >= 3 {
					unlock(14, j.Last)
				}
			}
			if j.Start > 0 && !j.Partial && time.Unix(j.Start, 0).In(now.Location()).Year() < when.Year() {
				unlock(15, j.Last)
			}
			if j.CachePlan/60 == 71 || (timed && j.Last < slicerTimeOnly && j.Seconds/60 == 71) {
				unlock(19, j.Last)
			}
			if onlyBlack {
				blackRun++
			} else {
				blackRun = 0
			}
			if blackRun >= 10 {
				unlock(21, j.Last)
			}
			if len(materialTypes) >= 5 {
				unlock(22, j.Last)
			}
		} else {
			blackRun = 0
		}
		if when.Hour() < 5 {
			unlock(1, j.Last)
		}
		colors := map[string]bool{}
		for _, part := range j.Parts {
			if part.Grams <= 0 && part.Meters <= 0 {
				continue
			}
			color := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(part.Color), "#"))
			if len(color) == 8 {
				color = color[:6]
			}
			if len(color) == 6 {
				if _, err := hex.DecodeString(color); err == nil {
					colors[color] = true
				}
			}
		}
		if len(colors) >= 4 {
			unlock(3, j.Last)
		}
		if j.Plausibility != "review" && j.Plausibility != "excluded" {
			d := day(when)
			if dayColors[d] == nil {
				dayColors[d] = map[string]bool{}
			}
			for color := range colors {
				dayColors[d][color] = true
			}
			if len(dayColors[d]) >= 10 {
				unlock(20, j.Last)
			}
		}
		if f := lastFailure[j.SN]; j.SN != "" && f > 0 && j.Last > f && j.Last-f <= 86400 {
			unlock(6, j.Last)
		}
		if when.Month() == time.December && when.Day() >= 24 && when.Day() <= 26 {
			unlock(7, j.Last)
		}
		if when.Month() == time.January && when.Day() == 1 {
			unlock(8, j.Last)
		}
		if name != "" {
			modelSuccess[name]++
			if modelSuccess[name] >= 5 {
				unlock(9, j.Last)
			}
			delete(failedRuns, key)
		}
		d := day(when)
		if !haveFirst {
			firstDay = d
			haveFirst = true
		}
		if d-firstDay >= 365 {
			unlock(10, j.Last)
		}
		if j.SN != "" && j.Start > 0 && j.Start < j.Last && !j.Partial {
			events = append(events, event{j.Start, j.Last, j.SN, true, i}, event{j.Last, j.Last, j.SN, false, i})
		}
	}
	// Sweep over recorded intervals, treating equal end/start times as non-overlapping.
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].at == events[j].at {
			return !events[i].start && events[j].start
		}
		return events[i].at < events[j].at
	})
	active := map[int]event{}
	for _, e := range events {
		if !e.start {
			delete(active, e.id)
			continue
		}
		active[e.id] = e
		if len(active) < 3 {
			continue
		}
		ends := map[string]int64{}
		for _, a := range active {
			if ends[a.serial] == 0 || a.end < ends[a.serial] {
				ends[a.serial] = a.end
			}
		}
		if len(ends) < 3 {
			continue
		}
		times := make([]int64, 0, len(ends))
		for _, end := range ends {
			times = append(times, end)
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		unlock(2, times[2])
	}
	newSecretAwards(sortJobs, now, unlock)
	festiveAwards(sortJobs, now, unlock)
	// The holiday bonus needs every festive pin and the 29th of February, in whichever years they were earned.
	var latest int64
	for i, id := range secretIDs {
		if id >= 32 && id <= 68 || id == 81 {
			if c.Pins[i].Date == 0 {
				latest = 0
				break
			}
			latest = max(latest, c.Pins[i].Date)
		}
	}
	unlock(82, latest)
	return c
}

package world

// Threat is how near war has come to a town, as far as its people can see. In
// quiet times nobody is a soldier.
type Threat int

const (
	Quiet     Threat = iota
	Uneasy           // a rival of their god has a town within reach
	Menaced          // an enemy has
	Embroiled        // their god is at war with one who has
	ThreatCount
)

func (t Threat) String() string {
	return [...]string{"quiet", "uneasy", "menaced", "embroiled"}[t]
}

// Called is how many soldiers a town keeps for every thousand people at each
// threat, Pressed how many once there is an army at the gate and Roused how many
// when it means to march itself.
var Called = [ThreatCount]int64{0, 20, 50, 80}

const (
	Pressed = 100
	Roused  = 130
)

const (
	// FitFrom and FitUntil are the ages, in human years, at which people can serve.
	FitFrom  = 17
	FitUntil = 50
)

// Watch is what a town makes of its enemies and what it has been asked to do.
type Watch struct {
	Threat Threat `json:"threat,omitempty"`
	// Target is the region, plus one, that the god By has called on people here to
	// march to, on the day Since. Nobody speaks of it any more after the day Until.
	Target int   `json:"target,omitempty"`
	By     int   `json:"by,omitempty"`
	Since  int64 `json:"since,omitempty"`
	Until  int64 `json:"until,omitempty"`
	// Tired is the day until which those who came home last want to stay there.
	Tired int64 `json:"tired,omitempty"`
}

// Siege is what soldiers from elsewhere are doing to a town.
type Siege struct {
	// By is the god whose soldiers they are, or zero while there are none, Men how
	// many of them there are and Since the day they came.
	By    int   `json:"by,omitempty"`
	Men   int64 `json:"men,omitempty"`
	Since int64 `json:"since,omitempty"`
	// Tile is where they have pitched their tents.
	Tile int `json:"tile,omitempty"`
	// Worn is how far the defence is worn down, One being the end of it.
	Worn int64 `json:"worn,omitempty"`
	// Fallen is the day they broke in, plus one. From then on they hold the town.
	Fallen int64 `json:"fallen,omitempty"`
	// Rest is the day until which the town is left alone after all that.
	Rest int64 `json:"rest,omitempty"`
}

// Army is the soldiers of one town, away from home. They stay on the roll of their
// town, and what they eat and carry has come out of its stores.
type Army struct {
	ID   int64 `json:"id"`
	God  int   `json:"god"`  // whom they fight for
	Home int   `json:"home"` // region
	To   int   `json:"to"`   // region they are going to or camped in, or came from
	// Set is how many set out and Men how many are left.
	Set int64 `json:"set"`
	Men int64 `json:"men"`
	// Captain is who leads them.
	Captain int64 `json:"captain,omitempty"`
	Weapons int64 `json:"weapons"`
	Food    int64 `json:"food"`
	Morale  int64 `json:"morale"` // 0 to One
	// Left and Due are the days of the march they are on or were last on.
	Left   int64 `json:"left"`
	Due    int64 `json:"due"`
	Camped bool  `json:"camped,omitempty"` // they have arrived
	Back   bool  `json:"back,omitempty"`   // they are on their way home
	// Loot and Coins are what they bring with them.
	Loot  Stock `json:"loot"`
	Coins int64 `json:"coins,omitempty"`
}

// Besieged reports whether an army lies before the town, and Held whether one has
// taken it.
func (s *Settlement) Besieged() bool { return s.Siege.By != 0 && s.Siege.Fallen == 0 }
func (s *Settlement) Held() bool     { return s.Siege.By != 0 && s.Siege.Fallen != 0 }

// Fit reports whether someone is of an age to serve.
func (s *Settlement) Fit(n *Person) bool {
	age := s.Traits().HumanAge(n.Age)
	return age >= FitFrom && age <= FitUntil
}

// Muster is how many soldiers the town wants, at home and away.
func (s *Settlement) Muster() int64 {
	share := Called[s.Watch.Threat]
	switch {
	case s.Held():
		return 0 // whoever holds the town keeps the arms
	case s.Watch.Target != 0:
		share = Roused
	case s.Besieged():
		share = Pressed
	}
	return s.People.Total() * share / One
}

// Soldiers counts those who are at home.
func (s *Settlement) Soldiers() int64 {
	var n int64
	for i := range s.People.Persons {
		if s.People.Persons[i].Garrison() {
			n++
		}
	}
	return n
}

// Garrison reports whether someone is a soldier at home.
func (n *Person) Garrison() bool { return n.Job == Soldier && n.Army == 0 }

// Army finds the army a town has sent out, or nil. No town has two.
func (g *Globe) Army(home int) *Army {
	for i := range g.Armies {
		if g.Armies[i].Home == home {
			return &g.Armies[i]
		}
	}
	return nil
}

// Has reports whether someone is out with this army.
func (a *Army) Has(n *Person) bool { return n.Army == a.ID }

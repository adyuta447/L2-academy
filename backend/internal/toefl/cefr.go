package toefl

// CefrCut is the minimum scores that place a test taker at a CEFR level.
type CefrCut struct {
	Level        string
	TotalMin     int
	ListeningMin int
	StructureMin int
	ReadingMin   int
}

// CefrSource names where the cut scores come from; it is stored next to them so an admin can see it.
// The 2011 study (RM-11-33) gives slightly different numbers and is deliberately not used (PLAN §8 #2).
const CefrSource = "ETS TOEFL ITP scoring page; Level 1 score descriptors (2025)"

// CefrCuts lists the levels from highest to lowest. Below the last one the level is A1.
var CefrCuts = []CefrCut{
	{"C1", 620, 62, 64, 60},
	{"B2", 543, 55, 53, 55},
	{"B1", 433, 46, 43, 41},
	{"A2", 343, 38, 32, 33},
}

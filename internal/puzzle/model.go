package puzzle

type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
)

type Puzzle struct {
	CipherText    string            `json:"cipher_text"`
	PlainText     string            `json:"plain_text"`
	Mapping       map[string]string `json:"mapping"`
	RevealedKeys  []string          `json:"revealed_keys"`
	Difficulty    Difficulty        `json:"difficulty"`
	Theme         string            `json:"theme"`
	CreditsReward int               `json:"credits_reward"`
}

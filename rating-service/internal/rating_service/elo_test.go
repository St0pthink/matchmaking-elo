package rating_service

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type EloSuite struct {
	suite.Suite
}

func (s *EloSuite) TestEloWin() {
	want := 29

	got := elo(1000, 1400, 32, true)

	assert.Equal(s.T(), got, want)
}

func (s *EloSuite) TestEloLose() {
	want := -3

	got := elo(1000, 1400, 32, false)

	assert.Equal(s.T(), got, want)
}

func TestEloSuite(t *testing.T) {
	suite.Run(t, new(EloSuite))
}

package tests

import (
	"goto/src/cmd"
	"testing"

	"github.com/spf13/cobra"
)

func TestTemporalFlagPassed(t *testing.T) {
	c := &cobra.Command{}
	c.Flags().BoolP("temporal", "t", false, "")
	if cmd.TemporalFlagPassed(c) {
		t.Error("Expected TemporalFlagPassed to be false when flag is not set")
	}

	c = &cobra.Command{}
	c.Flags().BoolP("temporal", "t", false, "")
	_ = c.Flags().Set("temporal", "true")
	if !cmd.TemporalFlagPassed(c) {
		t.Error("Expected TemporalFlagPassed to be true when flag is set")
	}
}

func TestFlagPassed(t *testing.T) {
	c := &cobra.Command{}
	c.Flags().BoolP("myflag", "m", false, "")

	if cmd.FlagPassed(c, "myflag") {
		t.Error("Expected FlagPassed to be false when flag is not changed")
	}

	_ = c.Flags().Set("myflag", "true")
	if !cmd.FlagPassed(c, "myflag") {
		t.Error("Expected FlagPassed to be true when flag is changed")
	}
}

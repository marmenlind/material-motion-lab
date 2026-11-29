package analysis

import "github.com/marmenlind/material-motion-lab/internal/motion"

type Reference = motion.Reference

func ReferencePresets() []Reference                { return motion.ReferencePresets() }
func ReferencePreset(id string) (Reference, error) { return motion.ReferencePreset(id) }

package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/creasty/defaults"
	"gopkg.in/validator.v2"

	"github.com/kimdre/doco-cd/internal/logger"
)

var (
	ErrInvalidCronConfig = errors.New("invalid cron configuration")
	ErrBothCronConfigSet = errors.New("both CRON_CONFIG and CRON_CONFIG_FILE are set, please use one or the other")
	ErrCronScheduleEmpty = errors.New("cron schedule cannot be empty")
)

type CronConfig struct {
	CloneUrl     HttpUrl         `yaml:"url" json:"url" validate:"httpUrl"`                    // CloneUrl is the URL to clone the Git repository that is used to cron poll for changes
	Reference    string          `yaml:"reference" json:"reference" default:"refs/heads/main"` // Reference is the Git reference to the deployment, e.g., refs/heads/main, main, refs/tags/v1.0.0 or v1.0.0
	Schedule     string          `yaml:"schedule" validate:"nonzero"`                          // Schedule is the cron expression
	CustomTarget string          `yaml:"target" json:"target" default:""`                      // CustomTarget is the name of an optional custom deployment config file, e.g. ".doco-cd.custom-name.yaml"
	Deployments  []*DeployConfig `yaml:"deployments" json:"deployments" default:"[]"`          // Deployments allows defining deployment configs inline in the cron configuration
}

// LogValue implements the slog.LogValuer interface for CronConfig.
func (c CronConfig) LogValue() slog.Value {
	return logger.BuildLogValue(c, "Deployments.Internal")
}

// Validate checks if the CronConfig is valid.
func (c *CronConfig) Validate() error {
	if c.CloneUrl == "" {
		return fmt.Errorf("%w: url", ErrKeyNotFound)
	}

	if c.Reference == "" {
		return fmt.Errorf("%w: reference", ErrKeyNotFound)
	}

	if c.Schedule == "" {
		return ErrCronScheduleEmpty
	}

	if len(c.Deployments) > 0 {
		for _, d := range c.Deployments {
			if err := defaults.Set(d); err != nil {
				return err
			}
			if d.Reference == "" {
				d.Reference = c.Reference
			}
			if err := d.validateConfig(); err != nil {
				return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
			}
		}
		if err := validateUniqueProjectNames(c.Deployments); err != nil {
			return err
		}
	}

	err := validator.Validate(c)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidCronConfig, err)
	}

	return nil
}

func (c *CronConfig) String() string {
	return fmt.Sprintf("CronConfig{CloneUrl: %s, Reference: %s, Schedule: %s}", c.CloneUrl, c.Reference, c.Schedule)
}

func (c *CronConfig) UnmarshalYAML(unmarshal func(any) error) error {
	err := defaults.Set(c)
	if err != nil {
		return err
	}

	type Plain CronConfig
	if err := unmarshal((*Plain)(c)); err != nil {
		return err
	}
	return nil
}

func (c *CronConfig) UnmarshalJSON(data []byte) error {
	err := defaults.Set(c)
	if err != nil {
		return err
	}

	type Plain CronConfig
	if err := json.Unmarshal(data, (*Plain)(c)); err != nil {
		return err
	}
	return nil
}

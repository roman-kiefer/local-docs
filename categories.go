package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var categoryNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func categoryFlag(fs *flag.FlagSet) *string {
	return fs.String("category", "", "category name (uses default_category when omitted)")
}

func loadConfig(root string) (Config, error) {
	var cfg Config
	b, err := os.ReadFile(filepath.Join(root, "config.json"))
	if err != nil {
		return cfg, fmt.Errorf("config.json: %w (run init first)", err)
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, fmt.Errorf("config.json: %w", err)
	}
	if cfg.Categories == nil {
		if cfg.DefaultCategory != "" {
			return cfg, errors.New("default_category requires categories")
		}
		return cfg, nil
	}
	if len(cfg.Categories) == 0 {
		return cfg, errors.New("categories must contain at least one category")
	}
	if len(cfg.Sources) != 0 || len(cfg.WebSources) != 0 {
		return cfg, errors.New("move top-level sources and web_sources into categories")
	}
	categories := make(map[string]CategorySources, len(cfg.Categories))
	for name, sources := range cfg.Categories {
		if !categoryNamePattern.MatchString(name) {
			return cfg, fmt.Errorf("invalid category name %q (use letters A-Z, digits, hyphens or underscores and start with a letter or digit)", name)
		}
		key := strings.ToLower(name)
		if _, exists := categories[key]; exists {
			return cfg, fmt.Errorf("duplicate category name %q (category names are case-insensitive)", key)
		}
		categories[key] = sources
	}
	cfg.Categories = categories
	cfg.DefaultCategory = strings.ToLower(cfg.DefaultCategory)
	if _, exists := categories[cfg.DefaultCategory]; cfg.DefaultCategory != "" && !exists {
		return cfg, fmt.Errorf("unknown default_category %q (available: %s)", cfg.DefaultCategory, strings.Join(categoryNames(cfg), ", "))
	}
	return cfg, nil
}

func categoryNames(cfg Config) []string {
	names := make([]string, 0, len(cfg.Categories))
	for name := range cfg.Categories {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func listCategories(root string) error {
	cfg, err := loadConfig(root)
	if err != nil {
		return err
	}
	for _, name := range categoryNames(cfg) {
		if name == cfg.DefaultCategory {
			fmt.Println(name + "\tdefault")
		} else {
			fmt.Println(name)
		}
	}
	return nil
}

func resolveIndex(root, category string, requireSources bool) (string, Config, error) {
	cfg, err := loadConfig(root)
	if err != nil {
		if !requireSources && category == "" && errors.Is(err, os.ErrNotExist) {
			return dataDir(root, ""), cfg, nil
		}
		return "", cfg, err
	}
	indexDir := dataDir(root, cfg.DataDir)
	if cfg.Categories != nil {
		category = strings.ToLower(category)
		if category == "" {
			category = cfg.DefaultCategory
		}
		sources, exists := cfg.Categories[category]
		if !exists {
			available := strings.Join(categoryNames(cfg), ", ")
			if category == "" {
				return "", cfg, fmt.Errorf("choose --category (available: %s)", available)
			}
			return "", cfg, fmt.Errorf("unknown category %q (available: %s)", category, available)
		}
		cfg.Sources, cfg.WebSources = sources.Sources, sources.WebSources
		// Prefix the name so even a category such as "con" is a valid Windows directory.
		indexDir = filepath.Join(indexDir, "categories", "category-"+category)
	} else if category != "" {
		return "", cfg, fmt.Errorf("unknown category %q (no categories configured)", category)
	}
	if requireSources {
		if err := validateSources(root, &cfg); err != nil {
			return "", cfg, err
		}
	}
	return indexDir, cfg, nil
}

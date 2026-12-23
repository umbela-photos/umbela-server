package core

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	pb "umbela-server/internal/api/pb"
	"umbela-server/internal/config"
	"umbela-server/internal/crypto"
	"umbela-server/internal/vault"
)

// AddImages encrypts the photos of a folder into the vault.
func AddImages(ctx context.Context, vaultPath string, KEK []byte, addImagesPath string, albums bool) error {
	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return fmt.Errorf("reading server key configuration: %w", err)
	}
	defer crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK)

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		return fmt.Errorf("reading server configuration: %w", err)
	}

	return vault.AddPhotos(ctx, serverCfg.DBPath, serverCfg.FilesDir, addImagesPath, albums, KEK, serverCfg.OldFilesDirs...)
}

// ApplyAI runs the models over the photos that are missing them.
func ApplyAI(ctx context.Context, vaultPath string, KEK []byte) error {
	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return fmt.Errorf("reading server key configuration: %w", err)
	}
	defer crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK)

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		return fmt.Errorf("reading server configuration: %w", err)
	}

	return vault.ApplyAI(ctx, serverCfg.DBPath, serverCfg.FilesDir, KEK, serverCfg.OldFilesDirs...)
}

// AddAIModel adds a detection or classification model to the vault. An empty
// name takes the one of the file, and a 0 threshold keeps the one of the model.
func AddAIModel(ctx context.Context, vaultPath string, KEK []byte, path, name string, detection bool, threshold float32) (*pb.ModelItem, error) {
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}

	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return nil, fmt.Errorf("reading server key configuration: %w", err)
	}
	defer crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK)

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		return nil, fmt.Errorf("reading server configuration: %w", err)
	}

	return vault.AddModel(ctx, serverCfg.DBPath, serverCfg.FilesDir, path, name, detection, threshold, KEK)
}

// Takeout saves the original photos, decrypted, in an empty folder.
func Takeout(ctx context.Context, vaultPath string, KEK []byte, outDir string) error {
	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return fmt.Errorf("reading server key configuration: %w", err)
	}
	defer crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK)

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		return fmt.Errorf("reading server configuration: %w", err)
	}

	return vault.Takeout(ctx, serverCfg.DBPath, serverCfg.FilesDir, outDir, KEK, serverCfg.OldFilesDirs...)
}

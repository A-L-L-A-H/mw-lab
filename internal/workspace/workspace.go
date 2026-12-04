package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/A-L-L-A-H/mw-lab/internal/githttp"
)

var (
	ErrManifestNotFound = errors.New("workspace manifest not found")
	ErrInvalidManifest  = errors.New("invalid workspace manifest")
)

type Config struct {
	ManifestPath string // path to workspace.json
	ReposRoot    string // root directory where repos are cloned (e.g., Z:\repo)
}

type Manifest struct {
	SchemaVersion string         `json:"schemaVersion"`
	Workspace     string         `json:"workspace"`
	Organization  string         `json:"organization"`
	CargoTargetRoot string       `json:"cargoTargetRoot"`
	Repositories  []ManifestRepo `json:"repositories"`
}

type ManifestRepo struct {
	Name         string `json:"name"`
	GitHub       string `json:"github"`
	DefaultBranch string `json:"defaultBranch"`
	Stack        string `json:"stack"`
	Port         any    `json:"port"` // can be int, null, or missing
	Profile      string `json:"profile"`
	Pillar       string `json:"pillar"`
	BuildCmd     string `json:"buildCmd"`
	TestCmd      string `json:"testCmd"`
	Path         string `json:"path,omitempty"` // relative path from ReposRoot
	Root         string `json:"root,omitempty"` // alternate root
}

type WorkspaceStatus string

const (
	StatusClean    WorkspaceStatus = "clean"
	StatusDirty    WorkspaceStatus = "dirty"
	StatusMissing  WorkspaceStatus = "missing"
	StatusMismatch WorkspaceStatus = "mismatch"
	StatusOrphan   WorkspaceStatus = "orphan"
)

type RepoWorkspaceInfo struct {
	Owner       string          `json:"owner"`
	Name        string          `json:"name"`
	Profile     string          `json:"profile"`
	Status      WorkspaceStatus `json:"status"`
	Branch      string          `json:"branch"`
	DirtyCount  int             `json:"dirtyCount"`
	RemoteMatch bool            `json:"remoteMatch"`
	RemoteURL   string          `json:"remoteUrl,omitempty"`
}

type WorkspaceResponse struct {
	Workspace string               `json:"workspace"`
	Organization string            `json:"organization"`
	Repos     []RepoWorkspaceInfo  `json:"repos"`
	Summary   map[WorkspaceStatus]int `json:"summary"`
}

type Service struct {
	config     Config
	gitManager *githttp.Manager
	manifest   *Manifest
}

func NewService(config Config, gitManager *githttp.Manager) (*Service, error) {
	if strings.TrimSpace(config.ManifestPath) == "" {
		return nil, fmt.Errorf("%w: manifest path is required", ErrInvalidManifest)
	}
	if _, err := os.Stat(config.ManifestPath); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrManifestNotFound, config.ManifestPath)
	}
	if strings.TrimSpace(config.ReposRoot) == "" {
		return nil, fmt.Errorf("%w: repos root is required", ErrInvalidManifest)
	}
	return &Service{
		config:     config,
		gitManager: gitManager,
	}, nil
}

func (s *Service) LoadManifest() error {
	data, err := os.ReadFile(s.config.ManifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("parse manifest: %w", err)
	}
	s.manifest = &manifest
	return nil
}

func (s *Service) GetManifest() *Manifest {
	return s.manifest
}

func (s *Service) resolveRepoDir(repo ManifestRepo) string {
	// If path is declared, resolve relative to ReposRoot (which is the repository root, e.g., Z:\repo)
	if strings.TrimSpace(repo.Path) != "" {
		return filepath.Join(s.config.ReposRoot, repo.Path)
	}
	// Default: $ReposRoot/$name
	return filepath.Join(s.config.ReposRoot, repo.Name)
}

func (s *Service) checkRepoStatus(ctx context.Context, repo ManifestRepo) (RepoWorkspaceInfo, error) {
	repoDir := s.resolveRepoDir(repo)
	gitDir := filepath.Join(repoDir, ".git")

	info := RepoWorkspaceInfo{
		Owner:   s.manifest.Organization,
		Name:    repo.Name,
		Profile: repo.Profile,
		Status:  StatusMissing,
		Branch:  "-",
		DirtyCount: 0,
		RemoteMatch: false,
	}

	// Check if .git exists
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		return info, nil
	}

	// Get branch
	branch, err := s.getCurrentBranch(ctx, repoDir)
	if err != nil {
		branch = "UNBORN"
	}
	info.Branch = branch

	// Get remote URL
	remoteURL, _ := s.getRemoteURL(ctx, repoDir)
	info.RemoteURL = remoteURL

	// Check porcelain status
	porcelain, err := s.getPorcelainStatus(ctx, repoDir)
	if err != nil {
		return info, err
	}
	info.DirtyCount = len(porcelain)

	if info.DirtyCount > 0 {
		info.Status = StatusDirty
		return info, nil
	}

	// Clean repo - check if HEAD matches remote
	matches, err := s.headMatchesRemote(ctx, repoDir, branch)
	if err != nil {
		// If we can't determine, assume mismatch
		info.Status = StatusMismatch
		return info, nil
	}

	if matches {
		info.Status = StatusClean
		info.RemoteMatch = true
	} else {
		info.Status = StatusMismatch
		info.RemoteMatch = false
	}

	return info, nil
}

func (s *Service) getCurrentBranch(ctx context.Context, repoDir string) (string, error) {
	// Use git symbolic-ref --short HEAD
	out, err := githttp.RunGit(ctx, repoDir, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		// Try rev-parse as fallback
		out, err = githttp.RunGit(ctx, repoDir, "rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			return "", err
		}
	}
	branch := strings.TrimSpace(string(out))
	if branch == "" || branch == "HEAD" {
		return "UNBORN", nil
	}
	return branch, nil
}

func (s *Service) getRemoteURL(ctx context.Context, repoDir string) (string, error) {
	out, err := githttp.RunGit(ctx, repoDir, "remote", "get-url", "origin")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (s *Service) getPorcelainStatus(ctx context.Context, repoDir string) ([]string, error) {
	out, err := githttp.RunGit(ctx, repoDir, "status", "--porcelain")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var result []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		}
	}
	return result, nil
}

func (s *Service) headMatchesRemote(ctx context.Context, repoDir, branch string) (bool, error) {
	// Get local HEAD commit
	localOut, err := githttp.RunGit(ctx, repoDir, "rev-parse", "HEAD")
	if err != nil {
		return false, err
	}
	localSHA := strings.TrimSpace(string(localOut))

	// Get remote HEAD for the same branch
	remoteRef := "refs/remotes/origin/" + branch
	remoteOut, err := githttp.RunGit(ctx, repoDir, "rev-parse", remoteRef)
	if err != nil {
		// Try fetching first
		_, fetchErr := githttp.RunGit(ctx, repoDir, "fetch", "origin", branch)
		if fetchErr != nil {
			return false, fetchErr
		}
		remoteOut, err = githttp.RunGit(ctx, repoDir, "rev-parse", remoteRef)
		if err != nil {
			return false, err
		}
	}
	remoteSHA := strings.TrimSpace(string(remoteOut))

	return localSHA == remoteSHA, nil
}

func (s *Service) CheckAll(ctx context.Context) (WorkspaceResponse, error) {
	if s.manifest == nil {
		if err := s.LoadManifest(); err != nil {
			return WorkspaceResponse{}, err
		}
	}

	response := WorkspaceResponse{
		Workspace:   s.manifest.Workspace,
		Organization: s.manifest.Organization,
		Repos:       make([]RepoWorkspaceInfo, 0, len(s.manifest.Repositories)),
		Summary: map[WorkspaceStatus]int{
			StatusClean:    0,
			StatusDirty:    0,
			StatusMissing:  0,
			StatusMismatch: 0,
			StatusOrphan:   0,
		},
	}

	for _, repo := range s.manifest.Repositories {
		info, err := s.checkRepoStatus(ctx, repo)
		if err != nil {
			// On error, mark as missing but continue
			info.Status = StatusMissing
		}
		response.Repos = append(response.Repos, info)
		response.Summary[info.Status]++
	}

	return response, nil
}
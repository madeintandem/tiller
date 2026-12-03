package store

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWalkthroughBlockLoadsFullMinimalAndAbsent(t *testing.T) {
	t.Parallel()

	t.Run("full block", func(t *testing.T) {
		t.Parallel()
		data := []byte(`schema_version: 16
project: { name: P, key: p, kind: greenfield }
walkthrough:
  up: "bin/walkthrough up"
  down: "bin/walkthrough down"
  environments: [staging, qa]
  shared_store: true
`)
		m, err := ParseManifest(t.TempDir(), data)
		require.NoError(t, err)
		require.NotNil(t, m.Walkthrough)
		require.Equal(t, "bin/walkthrough up", m.Walkthrough.Up)
		require.Equal(t, "bin/walkthrough down", m.Walkthrough.Down)
		require.Equal(t, []string{"staging", "qa"}, m.Walkthrough.Environments)
		require.True(t, m.Walkthrough.SharedStore)
	})

	t.Run("minimal block", func(t *testing.T) {
		t.Parallel()
		data := []byte(`schema_version: 16
project: { name: P, key: p, kind: greenfield }
walkthrough:
  up: "bin/walkthrough up"
  down: "bin/walkthrough down"
`)
		m, err := ParseManifest(t.TempDir(), data)
		require.NoError(t, err)
		require.NotNil(t, m.Walkthrough)
		require.Equal(t, "bin/walkthrough up", m.Walkthrough.Up)
		require.Equal(t, "bin/walkthrough down", m.Walkthrough.Down)
		require.Empty(t, m.Walkthrough.Environments)
		require.False(t, m.Walkthrough.SharedStore)
	})

	t.Run("absent block", func(t *testing.T) {
		t.Parallel()
		data := []byte(`schema_version: 16
project: { name: P, key: p, kind: greenfield }
`)
		m, err := ParseManifest(t.TempDir(), data)
		require.NoError(t, err)
		require.Nil(t, m.Walkthrough)
	})

	t.Run("empty scalar value reads as undeclared", func(t *testing.T) {
		t.Parallel()
		data := []byte(`schema_version: 16
project: { name: P, key: p, kind: greenfield }
walkthrough:
`)
		m, err := ParseManifest(t.TempDir(), data)
		require.NoError(t, err)
		require.Nil(t, m.Walkthrough)
	})

	t.Run("empty mapping is present and invalid", func(t *testing.T) {
		t.Parallel()
		data := []byte(`schema_version: 16
project: { name: P, key: p, kind: greenfield }
walkthrough: {}
`)
		m, err := ParseManifest(t.TempDir(), data)
		require.NoError(t, err)
		require.NotNil(t, m.Walkthrough)
		require.Equal(t, []string{
			"walkthrough.up must be non-blank",
			"walkthrough.down must be non-blank",
		}, m.Walkthrough.Problems())
	})

	t.Run("malformed field types fail manifest parse", func(t *testing.T) {
		t.Parallel()
		badEnvs := []byte(`schema_version: 16
project: { name: P, key: p, kind: greenfield }
walkthrough:
  up: "bin/walkthrough up"
  down: "bin/walkthrough down"
  environments: staging
`)
		_, err := ParseManifest(t.TempDir(), badEnvs)
		require.Error(t, err)

		badShared := []byte(`schema_version: 16
project: { name: P, key: p, kind: greenfield }
walkthrough:
  up: "bin/walkthrough up"
  down: "bin/walkthrough down"
  shared_store: yes-please
`)
		_, err = ParseManifest(t.TempDir(), badShared)
		require.Error(t, err)
	})
}

func TestWalkthroughValidationProblems(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		block *WalkthroughBlock
		want  []string
	}{
		{
			name:  "nil receiver",
			block: nil,
			want:  nil,
		},
		{
			name: "valid block including non-exact production prefix",
			block: &WalkthroughBlock{
				Up:           "bin/walkthrough up",
				Down:         "bin/walkthrough down",
				Environments: []string{"staging", "production-eu"},
				SharedStore:  false,
			},
			want: nil,
		},
		{
			name: "blank up",
			block: &WalkthroughBlock{
				Up:   "   ",
				Down: "bin/walkthrough down",
			},
			want: []string{"walkthrough.up must be non-blank"},
		},
		{
			name: "blank down",
			block: &WalkthroughBlock{
				Up:   "bin/walkthrough up",
				Down: "\t",
			},
			want: []string{"walkthrough.down must be non-blank"},
		},
		{
			name: "blank environment",
			block: &WalkthroughBlock{
				Up:           "bin/walkthrough up",
				Down:         "bin/walkthrough down",
				Environments: []string{"staging", "  "},
			},
			want: []string{"walkthrough.environments[1] must be non-blank"},
		},
		{
			name: "production variants in fixed order",
			block: &WalkthroughBlock{
				Up:           "",
				Down:         "",
				Environments: []string{"production", "staging", "Production", " PROD ", " "},
			},
			want: []string{
				"walkthrough.up must be non-blank",
				"walkthrough.down must be non-blank",
				`walkthrough.environments cannot declare "production": production is forbidden`,
				`walkthrough.environments cannot declare "Production": production is forbidden`,
				`walkthrough.environments cannot declare "PROD": production is forbidden`,
				"walkthrough.environments[4] must be non-blank",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.block.Problems())
		})
	}
}

func TestWalkthroughValidationLoadAndGaps(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	manifest := `schema_version: 16
project: { name: P, key: p, kind: greenfield }
contributors:
  - { id: jc, name: JC Grubbs }
walkthrough:
  up: ""
  down: "bin/walkthrough down"
  environments: [staging, Production, " PROD "]
`
	require.NoError(t, WriteRepositoryFileAtomic(dir, filepath.Join(".tiller", "tiller.yml"), []byte(manifest)))
	require.NoError(t, WriteRepositoryFileAtomic(dir, filepath.Join(".tiller", "design", "00-index.md"), []byte("# index\n")))

	m, err := LoadManifest(dir)
	require.NoError(t, err, "loading must succeed with an invalid walkthrough block")

	gaps := m.Gaps()
	require.Len(t, gaps, 3)

	var msgs []string
	for _, g := range gaps {
		var envErr *EnvError
		require.True(t, errors.As(g, &envErr))
		require.Equal(t, 3, envErr.Code)
		require.Equal(t, ReasonInvalidWalkthrough, envErr.Reason)
		msgs = append(msgs, envErr.Msg)
	}
	require.Equal(t, m.Walkthrough.Problems(), msgs)
}

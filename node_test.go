package smugmug_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bzimmer/smugmug"
)

func TestNode(t *testing.T) {
	t.Parallel()
	a := assert.New(t)

	tests := []struct {
		name     string
		f        func(*smugmug.Node, error)
		filename string
		nodeID   string
		options  []smugmug.APIOption
		parent   bool
	}{
		{
			name:   "no response",
			nodeID: "zx4Fx",
			f: func(node *smugmug.Node, err error) {
				a.Error(err)
				a.Nil(node)
			},
		},
		{
			name:     "api option failure",
			nodeID:   "zx4Fx",
			filename: "testdata/node_zx4Fx.json",
			options:  []smugmug.APIOption{withError()},
			f: func(node *smugmug.Node, err error) {
				a.Error(err)
				a.ErrorIs(err, errFail)
				a.Nil(node)
			},
		},
		{
			nodeID:   "zx4Fx",
			filename: "testdata/node_zx4Fx.json",
			f: func(node *smugmug.Node, err error) {
				a.NoError(err)
				a.NotNil(node)
			},
		},
		{
			nodeID:   "kTR76",
			filename: "testdata/node_kTR76.json",
			f: func(node *smugmug.Node, err error) {
				a.NoError(err)
				a.NotNil(node)
				a.Equal("Folder", node.Type)
				a.Equal("zx4Fx", node.Parent.NodeID)
			},
		},
		{
			nodeID:   "JDVkPQ",
			filename: "testdata/node_JDVkPQ.json",
			f: func(node *smugmug.Node, err error) {
				a.NoError(err)
				a.NotNil(node)
				a.Equal("Album", node.Type)
			},
		},
		{
			nodeID:   "ZFJQ9",
			filename: "testdata/node_ZFJQ9_parent.json",
			parent:   true,
			f: func(node *smugmug.Node, err error) {
				a.NoError(err)
				a.NotNil(node)
				a.Equal("Folder", node.Type)
				a.Equal("zx4Fx", node.NodeID)
			},
		},
		{
			nodeID:   "ZFJQ9",
			filename: "testdata/node_ZFJQ9_parent.json",
			parent:   true,
			options:  []smugmug.APIOption{withError()},
			f: func(node *smugmug.Node, err error) {
				a.Error(err)
				a.ErrorIs(err, errFail)
				a.Nil(node)
			},
		},
		{
			name:     "bad expansion JSON causes error",
			nodeID:   "kTR76",
			filename: "testdata/node_kTR76_bad_expansion.json",
			f: func(node *smugmug.Node, err error) {
				a.Error(err)
				a.Nil(node)
			},
		},
	}

	for i := range tests {
		tt := tests[i]
		if tt.name == "" {
			tt.name = tt.filename
		}
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.filename == "" {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				http.ServeFile(w, r, tt.filename)
			}))
			defer svr.Close()
			mg, err := smugmug.NewClient(smugmug.WithBaseURL(svr.URL))
			a.NoError(err)

			q := mg.Node.Node
			if tt.parent {
				q = mg.Node.Parent
			}
			tt.f(q(context.TODO(), tt.nodeID, tt.options...))
		})
	}
}

func TestNodes(t *testing.T) {
	t.Parallel()
	a := assert.New(t)

	tests := []struct {
		status int
		name   string
		res    map[int]string
		f      func(*smugmug.Client)
	}{
		{
			name: "search iteration for search results",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.SearchIter(context.TODO(), func(_ *smugmug.Node) (bool, error) {
					n++
					return true, nil
				}, smugmug.WithSearch("", "Marmot"), smugmug.WithExpansions("HighlightImage"))
				a.Equal(19, n)
				a.NoError(err)
			},
			res: map[int]string{
				0: "testdata/node_children_zx4Fx_page_1.json",
				1: "testdata/node_children_zx4Fx_page_2.json",
			},
		},
		{
			name: "search iteration for search results fail",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.SearchIter(context.TODO(), func(_ *smugmug.Node) (bool, error) {
					n++
					return true, nil
				}, withError())
				a.Error(err)
				a.ErrorIs(err, errFail)
			},
			res: map[int]string{
				0: "testdata/node_children_zx4Fx_page_1.json",
				1: "testdata/node_children_zx4Fx_page_2.json",
			},
		},
		{
			name: "node iteration of children",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.ChildrenIter(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					n++
					return true, nil
				}, smugmug.WithExpansions("HighlightImage"))
				a.Equal(19, n)
				a.NoError(err)
			},
			res: map[int]string{
				0: "testdata/node_children_zx4Fx_page_1.json",
				1: "testdata/node_children_zx4Fx_page_2.json",
			},
		},
		{
			name: "node iteration of children fail",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.ChildrenIter(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					n++
					return true, nil
				}, withError())
				a.Error(err)
				a.ErrorIs(err, errFail)
			},
			res: map[int]string{
				0: "testdata/node_children_zx4Fx_page_1.json",
				1: "testdata/node_children_zx4Fx_page_2.json",
			},
		},
		{
			name: "node walk iteration",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.Walk(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					n++
					return true, nil
				}, smugmug.WithExpansions("HighlightImage"))
				// one node, eleven albums
				a.Equal(11+1, n)
				a.NoError(err)
			},
			res: map[int]string{
				0: "testdata/node_zx4Fx.json",
				1: "testdata/node_children_zx4Fx_albums_page_1.json",
				2: "testdata/node_children_zx4Fx_albums_page_2.json",
			},
		},
		{
			name: "node walk iteration to defined depth",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.WalkN(context.TODO(), "zx4Fx", func(node *smugmug.Node) (bool, error) {
					n++
					a.Equal("zx4Fx", node.NodeID)
					return true, nil
				}, 0)
				a.Equal(1, n)
				a.NoError(err)
			},
			res: map[int]string{
				0: "testdata/node_zx4Fx.json",
				1: "testdata/node_children_zx4Fx_albums_page_1.json",
				2: "testdata/node_children_zx4Fx_albums_page_2.json",
			},
		},
		{
			name: "node walk with type `unknown`",
			f: func(mg *smugmug.Client) {
				err := mg.Node.Walk(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					return true, nil
				})
				a.Error(err)
			},
			res: map[int]string{
				0: "testdata/node_zx4Fx_type_unknown.json",
			},
		},
		{
			name: "parents",
			f: func(mg *smugmug.Client) {
				var parents []string
				err := mg.Node.ParentsIter(context.TODO(), "g8CLb2", func(node *smugmug.Node) (bool, error) {
					parents = append(parents, node.NodeID)
					return true, nil
				})
				a.NoError(err)
				a.Equal(3, len(parents))
				a.Equal([]string{"g8CLb2", "T8q7k", "zx4Fx"}, parents)
			},
			res: map[int]string{
				0: "testdata/node_g8CLb2_parents.json",
			},
		},
		{
			name:   "parents fail",
			status: http.StatusForbidden,
			f: func(mg *smugmug.Client) {
				parents, _, err := mg.Node.Parents(context.TODO(), "g8CLb2")
				a.Error(err)
				a.Nil(parents)
			},
			res: map[int]string{
				0: "testdata/node_g8CLb2_parents.json",
			},
		},
		{
			name: "parents fail with api option",
			f: func(mg *smugmug.Client) {
				var parents []string
				err := mg.Node.ParentsIter(context.TODO(), "g8CLb2", func(node *smugmug.Node) (bool, error) {
					parents = append(parents, node.NodeID)
					return true, nil
				}, withError())
				a.Error(err)
				a.ErrorIs(err, errFail)
			},
			res: map[int]string{
				0: "testdata/node_g8CLb2_parents.json",
			},
		},
		{
			name: "node creation",
			f: func(mg *smugmug.Client) {
				nodelet := &smugmug.Nodelet{
					Name:        "foobar",
					URLName:     "Foobar",
					Description: "a foobar album",
				}
				node, err := mg.Node.Create(context.TODO(), "g8CLb2", nodelet)
				a.NoError(err)
				a.NotNil(node)
				a.Equal("xmQnCV", node.NodeID)
				a.Nil(node.Album)
			},
			res: map[int]string{
				0: "testdata/node_create_xmQnCV_.json",
			},
		},
		{
			name: "node creation with album expansion",
			f: func(mg *smugmug.Client) {
				nodelet := &smugmug.Nodelet{
					Type:    smugmug.TypeAlbum,
					Name:    "foobar",
					URLName: "Foobar",
				}
				node, err := mg.Node.Create(context.TODO(), "g8CLb2", nodelet, smugmug.WithExpansions("Album"))
				a.NoError(err)
				a.NotNil(node)
				a.Equal("xmQnCV", node.NodeID)
				a.NotNil(node.Album)
				a.Equal("nkm9b5", node.Album.AlbumKey)
			},
			res: map[int]string{
				0: "testdata/node_create_xmQnCV_album_expansion.json",
			},
		},
		{
			name: "node creation fails with api option",
			f: func(mg *smugmug.Client) {
				nodelet := &smugmug.Nodelet{Name: "foobar", URLName: "Foobar"}
				node, err := mg.Node.Create(context.TODO(), "g8CLb2", nodelet, withError())
				a.ErrorIs(err, errFail)
				a.Nil(node)
			},
			res: map[int]string{
				0: "testdata/node_create_xmQnCV_.json",
			},
		},
		{
			name: "bad expansion JSON in nodes causes error",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.ChildrenIter(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					n++
					return true, nil
				})
				a.Error(err)
				a.Equal(0, n)
			},
			res: map[int]string{
				0: "testdata/node_children_bad_expansion.json",
			},
		},
		{
			name:   "node creation server error",
			status: http.StatusForbidden,
			f: func(mg *smugmug.Client) {
				nodelet := &smugmug.Nodelet{Name: "foobar", URLName: "Foobar"}
				node, err := mg.Node.Create(context.TODO(), "g8CLb2", nodelet)
				a.Error(err)
				a.Nil(node)
			},
			res: map[int]string{},
		},
		{
			name: "node walk with fn returning error",
			f: func(mg *smugmug.Client) {
				err := mg.Node.Walk(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					return false, errors.New("fn error")
				})
				a.Error(err)
				a.Equal("fn error", err.Error())
			},
			res: map[int]string{
				0: "testdata/node_zx4Fx.json",
			},
		},
		{
			name: "node walk stops when fn returns false",
			f: func(mg *smugmug.Client) {
				var n int
				err := mg.Node.Walk(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					n++
					return false, nil // stop immediately
				})
				a.NoError(err)
				a.Equal(1, n)
			},
			res: map[int]string{
				0: "testdata/node_zx4Fx.json",
			},
		},
		{
			name:   "node walk fails when initial node lookup fails",
			status: http.StatusForbidden,
			f: func(mg *smugmug.Client) {
				err := mg.Node.Walk(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					return true, nil
				})
				a.Error(err)
			},
			res: map[int]string{},
		},
		{
			name: "node walk children iter fails",
			f: func(mg *smugmug.Client) {
				err := mg.Node.Walk(context.TODO(), "zx4Fx", func(_ *smugmug.Node) (bool, error) {
					return true, nil
				})
				a.Error(err)
			},
			res: map[int]string{
				// root folder node fetched successfully
				0: "testdata/node_zx4Fx.json",
				// children request fails (forbidden)
			},
		},
	}

	for i := range tests {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			var j int
			t.Parallel()
			svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if test.status != 0 {
					w.WriteHeader(test.status)
					return
				}
				fn, ok := test.res[j]
				j++
				if !ok {
					// No more responses configured: simulate a server error.
					w.WriteHeader(http.StatusForbidden)
					return
				}
				http.ServeFile(w, r, fn)
			}))
			defer svr.Close()

			mg, err := smugmug.NewClient(smugmug.WithBaseURL(svr.URL))
			a.NoError(err)
			test.f(mg)
		})
	}
}

func TestNodeCreateOptions(t *testing.T) {
	t.Parallel()
	a := assert.New(t)

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.Equal(http.MethodPost, r.Method)
		a.Equal("/node/g8CLb2!children", r.URL.Path)
		a.Equal("Album", r.URL.Query().Get("_expand"))
		http.ServeFile(w, r, "testdata/node_create_xmQnCV_album_expansion.json")
	}))
	defer svr.Close()

	mg, err := smugmug.NewClient(smugmug.WithBaseURL(svr.URL))
	a.NoError(err)

	nodelet := &smugmug.Nodelet{Type: smugmug.TypeAlbum, Name: "foobar", URLName: "Foobar"}
	node, err := mg.Node.Create(context.TODO(), "g8CLb2", nodelet, smugmug.WithExpansions("Album"))
	a.NoError(err)
	a.NotNil(node.Album)
	a.Equal("nkm9b5", node.Album.AlbumKey)
}

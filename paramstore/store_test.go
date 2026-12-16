package paramstore_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/cultureamp/parameter-store-exec/paramstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetParametersByPath(t *testing.T) {
	svc := paramstore.Service{Client: FakeClient{
		T:    t,
		Path: "/foo/bar",
		Pages: [][]types.Parameter{
			{
				param("/foo/bar/one", "first"),
				param("/foo/bar/two", "second"),
			},
			{
				param("/foo/bar/three", "third"),
			},
		},
		LastPageError: nil,
	}}
	params, err := svc.GetParametersByPath(t.Context(), "/foo/bar")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"/foo/bar/one":   "first",
		"/foo/bar/two":   "second",
		"/foo/bar/three": "third",
	}, params)
}

func TestGetParametersByPathDiscardsPartialResultsOnError(t *testing.T) {
	pageErr := errors.New("parameter request failed")
	svc := paramstore.Service{Client: FakeClient{
		T:    t,
		Path: "/foo/bar",
		Pages: [][]types.Parameter{
			{param("/foo/bar/one", "first")},
			nil,
		},
		LastPageError: pageErr,
	}}
	params, err := svc.GetParametersByPath(t.Context(), "/foo/bar")
	require.ErrorIs(t, err, pageErr)
	assert.Nil(t, params)
}

func param(name, value string) types.Parameter {
	return types.Parameter{Name: &name, Value: &value}
}

var _ ssm.GetParametersByPathAPIClient = FakeClient{}

type FakeClient struct {
	Path          string
	Pages         [][]types.Parameter
	T             *testing.T
	LastPageError error
}

func (f FakeClient) GetParametersByPath(ctx context.Context, input *ssm.GetParametersByPathInput, opts ...func(*ssm.Options)) (*ssm.GetParametersByPathOutput, error) {
	require.Equal(f.T, f.Path, aws.ToString(input.Path))
	require.True(f.T, aws.ToBool(input.Recursive))
	require.True(f.T, aws.ToBool(input.WithDecryption))

	pageNum, err := getPage(input.NextToken)
	if err != nil {
		return nil, err
	}

	if pageNum >= len(f.Pages) {
		return nil, errors.New("invalid page")
	}

	nextPage := pageNum + 1
	if nextPage == len(f.Pages) && f.LastPageError != nil {
		return nil, f.LastPageError
	}

	output := &ssm.GetParametersByPathOutput{Parameters: f.Pages[pageNum]}

	if nextPage < len(f.Pages) {
		output.NextToken = aws.String(strconv.Itoa(nextPage))
	}

	return output, nil
}

func getPage(nextToken *string) (int, error) {
	pageNum := 0

	var err error

	if nextToken != nil {
		pageNum, err = strconv.Atoi(*nextToken)
		if err != nil {
			return 0, err
		}
	}

	return pageNum, nil
}

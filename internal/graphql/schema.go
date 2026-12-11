package graphql

import (
	"fmt"
	"time"

	"github.com/graphql-go/graphql"
)

func buildSchema(source Source) (graphql.Schema, error) {
	radletType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Radlet",
		Fields: graphql.Fields{
			"id":            &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
			"healthy":       &graphql.Field{Type: graphql.NewNonNull(graphql.Boolean)},
			"stale":         &graphql.Field{Type: graphql.NewNonNull(graphql.Boolean)},
			"lastSeenAt":    &graphql.Field{Type: graphql.String, Resolve: resolveLastSeenAt},
			"version":       &graphql.Field{Type: graphql.String},
			"uptimeSeconds": &graphql.Field{Type: graphql.Int},
			"requestsTotal": &graphql.Field{Type: graphql.Int},
			"acceptsTotal":  &graphql.Field{Type: graphql.Int},
			"rejectsTotal":  &graphql.Field{Type: graphql.Int},
			"lastError":     &graphql.Field{Type: graphql.String},
		},
	})

	systemStatusType := graphql.NewObject(graphql.ObjectConfig{
		Name: "SystemStatus",
		Fields: graphql.Fields{
			"totalRadlets":   &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"healthyRadlets": &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"staleRadlets":   &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"requestsTotal":  &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"acceptsTotal":   &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"rejectsTotal":   &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
		},
	})

	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"radlets": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(radletType))),
				Resolve: func(graphql.ResolveParams) (any, error) {
					return source.Radlets(), nil
				},
			},
			"radlet": &graphql.Field{
				Type: radletType,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					id, _ := p.Args["id"].(string)
					view, ok := source.Radlet(id)
					if !ok {
						return nil, nil
					}
					return view, nil
				},
			},
			"systemStatus": &graphql.Field{
				Type: graphql.NewNonNull(systemStatusType),
				Resolve: func(graphql.ResolveParams) (any, error) {
					return source.SystemStatus(), nil
				},
			},
		},
	})

	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: queryType})
	if err != nil {
		return graphql.Schema{}, fmt.Errorf("build graphql schema: %w", err)
	}
	return schema, nil
}

func resolveLastSeenAt(p graphql.ResolveParams) (any, error) {
	view, ok := p.Source.(RadletView)
	if !ok {
		return nil, nil
	}
	if view.LastSeenAt.IsZero() {
		return nil, nil
	}
	return view.LastSeenAt.UTC().Format(time.RFC3339), nil
}

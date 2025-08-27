package main

import (
	"bytes"
	"strings"
	"text/template"
)

var httpTemplate = `
{{$svrType := .ServiceType}}
{{$svrName := .ServiceName}}

func Register{{.ServiceType}}HTTPServer(r *egin.Component, srv {{.ServiceType}}Server) {
	g := r.Group("{{.ServiceGroup}}")
	{{- range .Methods}}
	g.{{.Method}}("{{.Path}}", _{{$svrType}}_{{.Name}}{{.Num}}_HTTP_Handler(srv))
	{{- end}}
}

{{range .Methods}}
func _{{$svrType}}_{{.Name}}{{.Num}}_HTTP_Handler(srv {{$svrType}}Server) gin.HandlerFunc  {
	handler := util.WrapChain(func(ctx context.Context, req any) (any, error) {
		return srv.{{.Name}}(ctx, req.(*{{.Request}}))
	})
	fullMethod := "{{.FullMethod}}"

	return func(ctx *gin.Context) {
		var in {{.Request}}

		wrappedCtx := util.NewContext(ctx)

		if err := util.BindGRPC(wrappedCtx, &in{{.Body}}); err != nil {
			wrappedCtx.JSONErr(err)
			return
		}

		mctx, err := util.MockGRPC(ctx, fullMethod)
		if err != nil {
			wrappedCtx.JSONErr(err)
			return
		}

		out, err := handler(mctx, &in)
		if err != nil {
			wrappedCtx.JSONErr(err)
			return
		}

		reps := out.(*{{.Reply}})

		wrappedCtx.JSON(200, reps)
	}
}
{{end}}
`

type serviceDesc struct {
	ServiceType  string // Greeter
	ServiceName  string // helloworld.Greeter
	ServiceGroup string // /
	Metadata     string // api/helloworld/helloworld.proto
	Methods      []*methodDesc
	MethodSets   map[string]*methodDesc
}

type methodDesc struct {
	// grpc
	FullMethod string
	// method
	Name    string
	Num     int
	Request string
	Reply   string
	// http_rule
	Path         string
	Method       string
	HasVars      bool
	HasBody      bool
	Body         string
	ResponseBody string
}

func (s *serviceDesc) execute() string {
	s.MethodSets = make(map[string]*methodDesc)
	for _, m := range s.Methods {
		s.MethodSets[m.Name] = m
	}
	buf := new(bytes.Buffer)
	tmpl, err := template.New("http").Parse(strings.TrimSpace(httpTemplate))
	if err != nil {
		panic(err)
	}
	if err := tmpl.Execute(buf, s); err != nil {
		panic(err)
	}
	return strings.Trim(buf.String(), "\r\n")
}

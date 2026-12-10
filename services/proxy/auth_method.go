package proxy

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/yourheropaul/proxy-demo/stdlib/auth"
	"github.com/yourheropaul/proxy-demo/stdlib/notification"
	"github.com/yourheropaul/proxy-demo/stdlib/plaintext"
	"github.com/yourheropaul/proxy-demo/stdlib/server"
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

//go:generate go run github.com/dmarkham/enumer -type=AuthMethodType -json -text -yaml -transform=kebab
type AuthMethodType int

const (
	EmailConfirmation AuthMethodType = iota
)

type (
	AuthMethodConfig struct {
		StringIdentifier `yaml:",inline"`
		Type             AuthMethodType `yaml:"type"`
		TokenGenerator   string         `yaml:"token-generator"`
		EmailSender      string         `yaml:"email-sender"`
		AccessGroups     []string       `yaml:"access-groups"`
		Security         struct {
			ForceHTTPS                bool   `yaml:"force-https"`
			CheckAgainstKeyValueStore string `yaml:"check-against-key-value-store"`
		} `yaml:"security"`
	}

	AuthMethod struct {
		config       AuthMethodConfig
		token        *TokenGenerator
		emailSender  EmailSender
		accessGroups AccessGroupList
	}
)

func NewAuthMethod(
	config AuthMethodConfig,
	tokenManager Manager[*TokenGenerator],
	emailSenderManager Manager[EmailSender],
	accessGroupManager Manager[AccessGroup],
) (*AuthMethod, error) {
	if config.Type != EmailConfirmation {
		return nil, fmt.Errorf("only email-confirmation is supported")
	}

	token, err := tokenManager.Entry(config.TokenGenerator)
	if err != nil {
		return nil, err
	}

	emailSender, err := emailSenderManager.Entry(config.EmailSender)
	if err != nil {
		return nil, err
	}

	accessGroups := AccessGroupList{}

	for _, id := range config.AccessGroups {
		group, err := accessGroupManager.Entry(id)
		if err != nil {
			return nil, err
		}
		accessGroups = append(accessGroups, group)
	}

	return &AuthMethod{
		config:       config,
		token:        token,
		emailSender:  emailSender,
		accessGroups: accessGroups,
	}, nil
}

func (a *AuthMethod) LoginURLDefinition() string {
	return "/_/login/" + a.config.ID() + "/{Token}/{ForwardTo...}"
}

func (a *AuthMethod) LoginURL(token, forwardTo string) string {
	return "/_/login/" + a.config.ID() + "/" + token + "/" + url.QueryEscape(forwardTo)
}

func (a *AuthMethod) CookieName() string {
	return "proxy-auth-" + a.config.ID()
}

func NewAuthMethodManager(
	configs []AuthMethodConfig,
	token Manager[*TokenGenerator],
	emailSender Manager[EmailSender],
	accessGroupManager Manager[AccessGroup],
) (Manager[*AuthMethod], error) {
	output := Manager[*AuthMethod]{}
	for i, cfg := range configs {
		if cfg.ID() == "" {
			return nil, fmt.Errorf("entry %d doesn't have an ID", i)
		}
		instance, err := NewAuthMethod(cfg, token, emailSender, accessGroupManager)
		if err != nil {
			return output, err
		}
		output[cfg.ID()] = instance
	}
	return output, nil
}

func authLayout(n Node) Node {
	return HTML5(HTML5Props{
		Title:    "YHP Proxy",
		Language: "en",
		Head: []Node{
			Script(Src("https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4")),
			Link(Href("https://cdn.jsdelivr.net/npm/daisyui@5"), Rel("stylesheet"), Type("text/css")),
		},
		Body: []Node{n},
	})
}

func alertPanel(child Node) Node {
	return Div(Role("alert"), Class("alert alert-error"),
		SVG(Attr("xmlns", "http://www.w3.org/2000/svg"), Class("h-6 w-6 shrink-0 stroke-current"), Attr("fill", "none"), Attr("viewBox", "0 0 24 24"),
			El("path", Attr("stroke-linecap", "round"), Attr("stroke-linejoin", "round"), Attr("stroke-width", "2"), Attr("d", "M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z")),
		),
		child,
	)
}

func authMiddlewareForm(email string, err error) Node {
	return authLayout(
		Div(Class("flex flex-row min-h-screen justify-center items-center"),
			Form(Class("p-4 text-sm rounded-lg"), Method("post"), Action(""),
				H1(Class("font-bold mb-4"), Text("Log in to continue")),
				El("fieldset", Class("fieldset bg-base-200 border-base-300 rounded-box w-xs border p-4"),
					Input(Type("email"), Name("email"), Class("input"), Placeholder("Email"), Value(email), Required()),
					Button(Class("btn btn-neutral mt-4"), Text("Login")),
					Iff(
						err != nil,
						func() Node {
							return alertPanel(Span(Text(err.Error())))
						},
					),
				),
			),
		),
	)
}

func authMiddlewareFormSuccess() Node {
	return authLayout(
		Div(Class("flex flex-row min-h-screen justify-center items-center"),
			Div(Role("alert"), Class("alert alert-success"),
				SVG(Attr("xmlns", "http://www.w3.org/2000/svg"), Class("h-6 w-6 shrink-0 stroke-current"), Attr("fill", "none"), Attr("viewBox", "0 0 24 24"),
					El("path", Attr("stroke-linecap", "round"), Attr("stroke-linejoin", "round"), Attr("stroke-width", "2"), Attr("d", "M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z")),
				),
				Span(Text("Check your email for a verification link")),
			),
		),
	)
}

func authLoginEmailHTML(url string) Node {
	return Div(
		P(Text("Use this link to log in:")),
		P(A(Href(url), Text(url))),
	)
}

func authLoginEmailText(url string) Node {
	return plaintext.Block(
		plaintext.Paragraph("Use this link to log in:"),
		plaintext.Paragraph(url),
	)
}

func AuthMethodMiddleware(authMethod *AuthMethod, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email := ""

		if r.Method == "POST" {
			if err := r.ParseForm(); err != nil {
				//nolint
				authMiddlewareForm(email, err).Render(w)
				return
			}

			email = r.FormValue("email")

			if !authMethod.accessGroups.EmailAllowed(email) {
				w.WriteHeader(http.StatusForbidden)
				//nolint
				authMiddlewareForm(email, fmt.Errorf("You don't have access to this resource")).Render(w)
				return
			}

			token, err := authMethod.token.GenerateToken()
			if err != nil {
				//nolint
				authMiddlewareForm(email, err).Render(w)
				return
			}

			scheme := "http://"
			switch {
			case authMethod.config.Security.ForceHTTPS:
				scheme = "https://"
			case r.Header.Get("X-Forwarded-Proto") != "":
				scheme = r.Header.Get("X-Forwarded-Proto") + "://"
			case r.TLS != nil:
				scheme = "https://"
			}

			url := scheme + r.Host + authMethod.LoginURL(token.SignedString(), r.URL.String())

			message, err := notification.NewMessage(
				"Proxy login",
				authLoginEmailHTML(url),
				authLoginEmailText(url),
			)
			if err != nil {
				//nolint
				authMiddlewareForm(email, err).Render(w)
				return
			}

			if err := authMethod.emailSender.SendEmail(
				context.Background(),
				email,
				message,
			); err != nil {
				//nolint
				authMiddlewareForm(email, err).Render(w)
				return
			}

			//nolint
			authMiddlewareFormSuccess().Render(w)
			return
		}

		for _, c := range r.Cookies() {
			if c.Name == authMethod.CookieName() {
				if err := authMethod.token.VerifySignedToken(auth.SignedToken(c.Value)); err != nil {
					//nolint
					authMiddlewareForm(email, err).Render(w)
					return
				}

				next(w, r)
				return
			}
		}

		w.WriteHeader(http.StatusUnauthorized)

		// nolint
		authMiddlewareForm(email, nil).Render(w)
	}
}

func authLoginPage(err error) Node {
	return authLayout(
		Div(Class("flex flex-row min-h-screen justify-center items-center"),
			Iff(
				err != nil,
				func() Node {
					return alertPanel(Span(Text(err.Error())))
				},
			),
		),
	)
}

type AuthMethodLoginRequest struct {
	Token     auth.SignedToken
	ForwardTo string
}

func AuthMethodLoginHandler(authMethod *AuthMethod) server.HTTPResolverFunc[AuthMethodLoginRequest] {
	return func(
		_ context.Context,
		req AuthMethodLoginRequest,
		w http.ResponseWriter,
		r *http.Request,
	) error {
		if err := authMethod.token.VerifySignedToken(req.Token); err != nil {
			output := authLoginPage(err)
			return output.Render(w)
		}

		redirectTo, err := url.QueryUnescape(req.ForwardTo)
		if err != nil {
			return nil
		}

		http.SetCookie(w, &http.Cookie{
			Name:  authMethod.CookieName(),
			Value: req.Token.SignedString(),
			Path:  "/",
		})

		http.Redirect(w, r, redirectTo, http.StatusSeeOther)

		return nil
	}
}

package tui

import (
	"net/mail"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/config"
)

type loginStep int

const (
	loginFullForm loginStep = iota
	loginEmailStep
	loginProviderStep
	loginAuthMethodStep
	loginAuthStep
	loginManualStep
)

type loginChoice int

const (
	loginNoChoice loginChoice = iota
	loginGoogleWorkspace
	loginMicrosoft365
	loginOtherProvider
	loginOAuth
	loginAppPassword
)

var loginProviderChoices = [...]struct {
	label    string
	provider string
}{
	loginGoogleWorkspace: {label: "Google Workspace", provider: config.ProviderGmail},
	loginMicrosoft365:    {label: "Microsoft 365 / Outlook", provider: "outlook"},
	loginOtherProvider:   {provider: "custom"},
}

func (m *Login) isGuided() bool {
	return m.step >= loginEmailStep && m.step <= loginAuthStep
}

func (m *Login) handleGuidedKey(key string) (tea.Cmd, bool) {
	if len(m.oauthStatus) > 0 {
		return nil, true
	}
	switch key {
	case "esc":
		if m.step == loginAuthStep {
			return m.returnFromLoginDetails(), true
		}
		if m.step == loginAuthMethodStep {
			if m.providerChoice == loginNoChoice {
				return m.returnToEmail(), true
			}
			return m.returnToProviderMenu(), true
		}
		if m.step == loginProviderStep {
			return m.returnToEmail(), true
		}
		return func() tea.Msg { return GoToChoiceMenuMsg{} }, true
	case "f2":
		if m.step == loginProviderStep {
			return m.chooseLoginProvider(loginOtherProvider), true
		}
		return m.openManualForm(), true
	case keyEnter:
		switch m.step {
		case loginEmailStep:
			return m.continueWithEmail(), true
		case loginProviderStep, loginAuthMethodStep:
			return m.chooseLoginOption(m.selectedLoginChoice()), true
		}
		return m.submitGuidedAccount(), true
	case "up", keyShiftTab:
		return nil, m.moveLoginChoice(-1)
	case keyDown, "tab":
		return nil, m.moveLoginChoice(1)
	}
	return nil, false
}

func (m *Login) continueWithEmail() tea.Cmd {
	email := strings.TrimSpace(m.inputs[inputEmail].Value())
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		m.inputError = "login.invalid_email"
		return m.focusField(inputEmail)
	}
	m.inputs[inputEmail].SetValue(email)
	provider := config.IMAPProviderForEmail(email)
	if provider == "" {
		m.step = loginProviderStep
		m.providerChoice = loginGoogleWorkspace
		m.inputError = ""
		return m.focusField(-1)
	}
	if provider == config.ProviderGmail || provider == "outlook" {
		return m.openAuthMethodMenu(provider)
	}
	return m.startLoginAuth(provider, false)
}

func (m *Login) selectedLoginChoice() loginChoice {
	switch m.step {
	case loginProviderStep:
		return m.providerChoice
	case loginAuthMethodStep:
		return m.authChoice
	default:
		return loginNoChoice
	}
}

func (m *Login) moveLoginChoice(delta loginChoice) bool {
	switch m.step {
	case loginProviderStep:
		const count = loginOtherProvider - loginGoogleWorkspace + 1
		m.providerChoice = loginGoogleWorkspace + (m.providerChoice-loginGoogleWorkspace+delta+count)%count
	case loginAuthMethodStep:
		if m.authChoice == loginOAuth {
			m.authChoice = loginAppPassword
		} else {
			m.authChoice = loginOAuth
		}
	default:
		return false
	}
	return true
}

func (m *Login) chooseLoginOption(choice loginChoice) tea.Cmd {
	m.freeScroll = false
	if m.step == loginAuthMethodStep {
		m.authChoice = choice
		return m.startLoginAuth(m.authProvider, choice == loginOAuth)
	}
	return m.chooseLoginProvider(choice)
}

func (m *Login) chooseLoginProvider(choice loginChoice) tea.Cmd {
	m.providerChoice = choice
	m.freeScroll = false
	provider := loginProviderChoices[choice].provider
	if choice == loginOtherProvider {
		m.inputs[inputProvider].SetValue(provider)
		return m.openManualForm()
	}
	return m.openAuthMethodMenu(provider)
}

func (m *Login) openAuthMethodMenu(provider string) tea.Cmd {
	m.resetLoginDetails(loginAuthMethodStep)
	m.authProvider = provider
	m.inputs[inputProvider].SetValue(provider)
	if m.authChoice == loginNoChoice {
		m.authChoice = loginOAuth
	}
	return m.focusField(-1)
}

func (m *Login) startLoginAuth(provider string, oauth bool) tea.Cmd {
	m.step = loginAuthStep
	m.inputError = ""
	m.inputs[inputProvider].SetValue(provider)
	if oauth {
		m.SetAuthMethod("oauth2")
		return m.focusField(-1)
	}
	m.SetAuthMethod("password")
	return m.focusField(inputPassword)
}

func (m *Login) submitGuidedAccount() tea.Cmd {
	password := m.inputs[inputPassword].Value()
	if !m.useOAuth2 && strings.TrimSpace(password) == "" {
		m.inputError = "login.app_password_required"
		return nil
	}
	return m.submitForm()
}

func (m *Login) openManualForm() tea.Cmd {
	m.step = loginManualStep
	m.inputError = ""
	m.inputs[inputPassword].Reset()
	m.updateFlags()
	m.sizeInputs()
	return m.focusField(inputProtocol)
}

func (m *Login) returnToEmail() tea.Cmd {
	m.providerChoice = loginNoChoice
	m.authChoice = loginNoChoice
	m.authProvider = ""
	m.resetLoginDetails(loginEmailStep)
	return m.focusField(inputEmail)
}

func (m *Login) returnFromLoginDetails() tea.Cmd {
	if m.authProvider != "" {
		return m.openAuthMethodMenu(m.authProvider)
	}
	if m.providerChoice == loginNoChoice {
		return m.returnToEmail()
	}
	return m.returnToProviderMenu()
}

func (m *Login) returnToProviderMenu() tea.Cmd {
	m.authChoice = loginNoChoice
	m.authProvider = ""
	m.resetLoginDetails(loginProviderStep)
	return m.focusField(-1)
}

func (m *Login) resetLoginDetails(step loginStep) {
	for i := range m.inputs {
		if i != inputEmail {
			m.inputs[i].Reset()
		}
	}
	m.inputs[inputProtocol].SetValue(protocolIMAP)
	m.inputs[inputPassword].EchoMode = textinput.EchoPassword
	m.step = step
	m.inputError = ""
	m.providerError = false
	m.freeScroll = false
	m.updateFlags()
	m.sizeInputs()
}

func (m *Login) guidedLines(inner int) []loginLine {
	var lines []loginLine
	switch {
	case m.step == loginEmailStep:
		lines = []loginLine{loginField(inputEmail)}
	case m.step == loginProviderStep:
		lines = noteLines(t("login.work_provider_prompt"), inner)
		lines = append(lines, loginBlank)
		for choice := loginGoogleWorkspace; choice <= loginOtherProvider; choice++ {
			label := loginProviderChoices[choice].label
			if choice == loginOtherProvider {
				label = t("login.other_provider")
			}
			lines = append(lines, loginLine{field: -1, text: label, choice: choice})
		}
	case m.step == loginAuthMethodStep:
		label := "login.google_oauth_option"
		if m.authProvider == "outlook" {
			label = "login.microsoft_oauth_option"
		}
		lines = noteLines(t("login.auth_method_prompt"), inner)
		lines = append(lines, loginBlank,
			loginLine{field: -1, text: t(label), choice: loginOAuth},
			loginLine{field: -1, text: t("login.app_password"), choice: loginAppPassword},
		)
	case m.useOAuth2:
		provider, setup, guide := "Outlook", "login.outlook_setup", "outlook"
		if m.provider() == config.ProviderGmail {
			provider, setup, guide = m.gmailLoginLabel(), "login.google_setup", "gmail"
		}
		lines = noteLines(provider+" · "+m.inputs[inputEmail].Value(), inner)
		lines = append(lines, loginHelpLines(t(setup), "https://github.com/dcaceresc/buzon/blob/master/docs/docs/setup-guides/"+guide+".md", inner)...)
	default:
		provider, url := m.gmailLoginLabel(), "https://support.google.com/accounts/answer/185833"
		switch m.provider() {
		case config.ProviderICloud:
			provider, url = "iCloud", "https://support.apple.com/102654"
		case "outlook":
			provider = "Outlook"
			url = "https://support.microsoft.com/en-us/accounts-billing/manage/how-to-get-and-use-app-passwords"
			if m.providerChoice == loginMicrosoft365 {
				url = "https://support.microsoft.com/en-us/accounts-billing/work-school/manage-app-passwords-for-a-work-or-school-account"
			}
		}
		lines = noteLines(provider+" · "+m.inputs[inputEmail].Value(), inner)
		lines = append(lines, loginField(inputPassword))
		if m.provider() == "outlook" {
			lines = append(lines, noteLines(t("login.tip_outlook_app_password"), inner)...)
		}
		lines = append(lines, loginHelpLines(t("login.get_app_password"), url, inner)...)
	}
	if m.inputError != "" {
		lines = append(lines, noteLines(t(m.inputError), inner)...)
	}
	return append(lines, m.oauthLines(inner)...)
}

func (m *Login) gmailLoginLabel() string {
	if m.providerChoice == loginGoogleWorkspace {
		return "Google Workspace"
	}
	return "Gmail"
}

func (m *Login) authMethodTip() string {
	if m.authChoice == loginOAuth {
		return t("login.tip_guided_oauth")
	}
	if m.authProvider == "outlook" {
		return t("login.tip_outlook_app_password")
	}
	return t("login.tip_google_app_password")
}

func loginHelpLines(label, url string, inner int) []loginLine {
	if inner <= 0 {
		return nil
	}
	style := lipgloss.NewStyle().Foreground(ui.AccentStrong).Underline(true)
	wrapped := wrapLines(labelSpaces.Replace(label), inner)
	lines := make([]loginLine, len(wrapped))
	for i, line := range wrapped {
		lines[i] = loginLine{field: -1, text: ansi.SetHyperlink(url) + style.Render(line) + ansi.ResetHyperlink()}
	}
	return lines
}

func (m *Login) guidedHints() []keyHint {
	if len(m.oauthStatus) > 0 {
		return nil
	}
	action := "editor.save"
	switch {
	case m.step == loginEmailStep:
		action = "login.continue"
	case m.step == loginProviderStep || m.step == loginAuthMethodStep:
		return formHints(
			[2]string{keyEnter, t("key_hints.select")},
			[2]string{"↑/↓", t("key_hints.navigate")},
			[2]string{"esc", t("editor.back")},
		)
	case m.useOAuth2 && m.provider() == config.ProviderGmail:
		action = "login.authorize_google"
	case m.useOAuth2:
		action = "login.authorize_microsoft"
	}
	return formHints(
		[2]string{keyEnter, t(action)},
		[2]string{"f2", t("login.advanced_setup")},
		[2]string{"esc", t("editor.back")},
	)
}

package components

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"chartgo/styles"
)

type KPICard struct {
	title      string
	value      string
	width      int
	titleStyle lipgloss.Style
	valueStyle lipgloss.Style
	border     lipgloss.Style
}

func NewKPICard(title, value string) *KPICard {
	return &KPICard{
		title:      title,
		value:      value,
		width:      20,
		titleStyle: styles.TitleStyle,
		valueStyle: styles.ValueStyle.Copy().Bold(true),
		border:     styles.BorderStyle,
	}
}

func (k *KPICard) SetTitle(title string) *KPICard {
	k.title = title
	return k
}

func (k *KPICard) SetValue(value string) *KPICard {
	k.value = value
	return k
}

func (k *KPICard) SetValueFloat(value float64, format string) *KPICard {
	if format == "" {
		format = "%.2f"
	}
	k.value = fmt.Sprintf(format, value)
	return k
}

func (k *KPICard) SetWidth(width int) *KPICard {
	k.width = width
	return k
}

func (k *KPICard) SetTitleStyle(style lipgloss.Style) *KPICard {
	k.titleStyle = style
	return k
}

func (k *KPICard) SetValueStyle(style lipgloss.Style) *KPICard {
	k.valueStyle = style
	return k
}

func (k *KPICard) SetBorderStyle(style lipgloss.Style) *KPICard {
	k.border = style
	return k
}

func (k *KPICard) Init() tea.Cmd {
	return nil
}

func (k *KPICard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return k, nil
}

func (k *KPICard) View() string {
	titleRendered := k.titleStyle.Render(k.title)
	valueRendered := k.valueStyle.Render(k.value)

	content := lipgloss.JoinVertical(lipgloss.Center, titleRendered, valueRendered)

	return k.border.Width(k.width).Align(lipgloss.Center).Render(content)
}

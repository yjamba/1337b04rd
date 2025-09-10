package templates

import (
	"html/template"
	"net/http"
)

var templates *template.Template

// truncate обрезает строку до max символов
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// LoadTemplates загружает шаблоны и регистрирует функции для использования в них
func LoadTemplates(pattern string) error {
	funcMap := template.FuncMap{
		"truncate": truncate, // <-- теперь функция доступна в шаблонах
	}

	var err error
	templates, err = template.New("").Funcs(funcMap).ParseGlob(pattern)
	return err
}

// Render рендерит шаблон с переданными данными
func Render(w http.ResponseWriter, name string, data any) error {
	return templates.ExecuteTemplate(w, name, data)
}

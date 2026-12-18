package i18n

import (
	"fmt"
	"strings"

	g "github.com/aldesgroup/goald/v2"
	"github.com/aldesgroup/goald/v2/_include/i18n/model"
	"github.com/aldesgroup/goald/v2/features/hstatus"
)

var GenericEPs = g.NewEndpointGroup("General", "Generic endpoints for common behaviors")

func init() {
	g.GetManyWithParams(listTranslations, g.WithOnlyFieldsOf[*Translation]()).
		InGroup(GenericEPs).
		TargetWith(model.Translation().Lang()).
		Label("List translations").
		Description("Returns the translations for the given route").
		SetPublic().
		SetCalledFromWebApp()
}

func listTranslations(webCtx g.WebContext, params *TranslationQuery) ([]*Translation, hstatus.Code, string) {
	// getting the targeted language
	langStr := webCtx.GetResourceRefOrIDs()[0]

	// not translating english - FOR NOW // TODO refine
	if langStr == "en" {
		return nil, hstatus.OK, ""
	}

	// transforming the namespace to remove the '/', that have been replaced by '_' in the file names
	params.Namespace = strings.ReplaceAll(params.Namespace, "/", "_")

	// getting the translations for the right language
	foundTranslations, errGet := getTranslations(webCtx.GetBloContext(), langStr, params.Namespace, params.Key)
	if errGet != nil {
		return nil, hstatus.InternalServerError, fmt.Sprintf("Error while searching for translations: %s", errGet)
	}
	if len(foundTranslations) == 0 {
		return nil, hstatus.NotFound, fmt.Sprintf("No translation found for lang = '%s' - namespace = '%s' - key = '%s'",
			langStr, params.Namespace, params.Key)
	}

	return foundTranslations, hstatus.OK, ""
}

// ------------------------------------------------------------------------------------------------
// Here is the code used for generating the VMAP (value mapper) files
// ------------------------------------------------------------------------------------------------
package goald

import (
	"fmt"
	"net/http"
	"path"
	"strconv"

	"reflect"
	"slices"
	"strings"
	"time"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/reflection"
	"github.com/aldesgroup/goald/v2/features/utils"
	"github.com/getkin/kin-openapi/openapi3"
	"go.yaml.in/yaml/v3"
)

// ------------------------------------------------------------------------------------------------
// Main function with triggering logic
// ------------------------------------------------------------------------------------------------

const openAPIHTMLTemplate = `<!doctype html>
<html>
  <head>
    <title>API Reference</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <script id="api-reference" type="application/yaml">
%s
    </script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>`

// Main function responsible for generating the API doc, eg data/api-doc.yaml (or custom path)
func (thisServer *server) generateOpenAPIDoc(srcdirs []string, docpath string, regen bool, servers string) {
	// checking the docpath
	core.PanicMsgIf(!strings.HasSuffix(docpath, ".yaml"), "The API doc path should end with .yaml")

	// first reason to generate: the regen is forced
	doRegen := regen

	// second reason: the API doc does not exist yet
	if !core.FileExists(docpath) {
		doRegen = true
	} else {
		// it exists, but is it recent enough? let's find out
		docModified := core.EnsureModTime(docpath)

		// let's check if a business object involved web exchanges has changed, or the endpoints code has changed
		doRegen = doRegen || thisServer.isWebModelsChanged(docModified) || thisServer.isCodeChanged(srcdirs, docModified, "--web.go", "--blo.go")
	}

	// let's do it if we must
	if doRegen {

		// generating the doc content
		doc, errGen := generateOpenAPIYAML(servers)
		core.PanicMsgIfErr(errGen, "Error while generating the API doc in YAML")

		// writing it out
		core.WriteBytesToFile(docpath, doc)
		thisServer.Info("New version for: " + docpath)

		// also writing the HTML version
		core.WriteStringToFile(strings.Replace(docpath, ".yaml", ".html", 1), openAPIHTMLTemplate, string(doc))
	}
}

// Checking if at least 1 business object involved in an endpoint has changed
func (thisServer *server) isWebModelsChanged(docModified time.Time) bool {
	// going over all the endpoints
	for _, ep := range restRegistry.endpoints {
		if ep.getResourceModel().getLastMod().After(docModified) {
			thisServer.Info(fmt.Sprintf("Output model '%s' for endpoint '%s %s' has changed!", ep.getResourceModel().GetName(), ep.getMethod(), ep.getLabel()))
			return true
		}
		if inputModel := ep.getInputOrParamsModel(); inputModel != nil && inputModel.getLastMod().After(docModified) {
			thisServer.Info(fmt.Sprintf("Input model '%s' for endpoint '%s %s' has changed!", inputModel.GetName(), ep.getMethod(), ep.getLabel()))
			return true
		}
	}

	return false
}

// Checks in all the given source directories if some web code has changed and is more recent than the given date
func (thisServer *server) isCodeChanged(srcdirs []string, docModified time.Time, suffixes ...string) bool {
	for _, codedir := range srcdirs {
		if core.DirExists(codedir) {
			if thisServer.checkCodeChanged(codedir, docModified, suffixes...) {
				return true
			}
		}
	}

	return false
}

// Checks in a the given source directory has some web code has changed more recent than the given date
func (thisServer *server) checkCodeChanged(codedir string, docModified time.Time, suffixes ...string) bool {
	for _, entry := range core.EnsureReadDir(codedir) {
		if entry.IsDir() {
			if thisServer.checkCodeChanged(path.Join(codedir, entry.Name()), docModified, suffixes...) {
				return true
			}
		} else {
			for _, suffix := range suffixes {
				if strings.HasSuffix(entry.Name(), suffix) {
					if filename := path.Join(codedir, entry.Name()); core.EnsureModTime(filename).After(docModified) {
						thisServer.Info("Endpoints might have changed with the latest change to this file: " + filename)
						return true
					}
				}
			}
		}
	}

	return false
}

// ------------------------------------------------------------------------------------------------
// Utils - building an actual Open API doc from our declared endpoints
// ------------------------------------------------------------------------------------------------

// This builds the content of the doc, based on the config, and the coded endpoints
func generateOpenAPIYAML(servers string) ([]byte, Error) {
	// the root of the doc
	doc := &openapi3.T{
		OpenAPI: "3.0.3",
		Info: &openapi3.Info{
			Title:       configObj.base().AppName,
			Version:     "v0.0.1", // this means "development version", and should be replaced with the actual version during the release process
			Description: configObj.base().AppDesc,
		},
		Paths: openapi3.NewPaths(),
		Components: &openapi3.Components{
			Schemas: openapi3.Schemas{},
		},
		Servers: openapi3.Servers{
			&openapi3.Server{
				URL:         "http://localhost:" + strconv.Itoa(configObj.base().Port),
				Description: "The local development environment",
			},
		},
	}

	// adding the remote servers
	for _, server := range strings.Split(servers, "|") {
		if parts := strings.SplitN(server, ":", 2); len(parts) == 2 {
			doc.Servers = append(doc.Servers, &openapi3.Server{
				URL:         parts[1],
				Description: fmt.Sprintf("The %s environment", parts[0]),
			})
		}
	}

	// adding each operations
	schemas := newSchemaBuilder(doc)
	for _, ep := range getSortedEndpointList() {
		if err := addEndpointToDoc(doc, schemas, ep); err != nil {
			return nil, err
		}
	}

	// adding the tags, based on the groups of the endpoints
	for _, group := range core.GetSortedValues(allEndpointGroups) {
		doc.Tags = append(doc.Tags, &openapi3.Tag{
			Name:        group.Name,
			Description: group.Description,
		})
	}

	// marshaling it
	bytes, err := yaml.Marshal(doc)
	if err != nil {
		return nil, TechErrorC(err, "Could not marshal OpenAPI doc to YAML")
	}
	return bytes, nil
}

// ------------------------------------------------------------------------------------------------
// Utils - working at the operation level
// ------------------------------------------------------------------------------------------------

// This is used to add an operation to a doc
func addEndpointToDoc(doc *openapi3.T, schemas *schemaBuilder, ep iEndpoint) Error {
	// the complete operation's path, using OpenAPI {param} syntax instead of httprouter :param
	basePath := ep.getOperationPath(false)
	openapiPath := basePath
	operationID := strings.ToLower(ep.getMethod()) + basePath
	for _, idProp := range ep.getIDProps() {
		openapiPath += "/{" + idProp.GetName() + "}"
		operationID += "/" + idProp.GetName()
	}

	pathItem := doc.Paths.Find(openapiPath)
	if pathItem == nil {
		pathItem = &openapi3.PathItem{}
		doc.Paths.Set(openapiPath, pathItem)
	}

	if ep.getGroup() == nil {
		return FuncError("Endpoint '%s' does not have a group", ep.getPathAsString())
	}

	op := &openapi3.Operation{
		Summary:     ep.getLabel(),
		Description: ep.getDescription(),
		Responses:   &openapi3.Responses{},
		OperationID: operationID,
		Tags:        []string{ep.getGroup().Name},
	}

	// ---------- PATH PARAM ----------
	for _, idProp := range ep.getIDProps() {
		op.Parameters = append(op.Parameters, &openapi3.ParameterRef{
			Value: &openapi3.Parameter{
				Name:        idProp.GetName(),
				In:          "path",
				Required:    true,
				Schema:      schemas.schemaFromPrimitiveType(idProp, ""),
				Description: "URL path parameter: " + getDescriptionFromFieldWithModel(idProp, idProp.ownerModel()),
			},
		})
	}

	// ---------- OUTPUT ----------
	outModel := ep.getResourceModel()
	if outModel != nil {
		// the schema depends on how the endpoint loads its resource
		ref := schemas.modelRef(outModel, ep.getLoadingConfig())

		op.Responses.Set("200", &openapi3.ResponseRef{
			Value: &openapi3.Response{
				Description: strPtr(fmt.Sprintf("'%s' was successful", ep.getLabel())),
				Content: openapi3.Content{
					"application/json": &openapi3.MediaType{
						Schema: ref,
					},
				},
			},
		})
	}

	// ---------- INPUT ----------
	inModel := ep.getInputOrParamsModel()
	if inModel != nil {

		if ep.isBodyInputRequired() {
			// === BODY INPUT ===
			// an input body can carry the direct relationships of the model, but nothing deeper
			ref := schemas.modelRef(inModel, firstLayerLoading(inModel))

			var action string
			if ep.getMethod() == http.MethodPost {
				action = "create"
			} else if ep.getMethod() == http.MethodPut {
				action = "update"
			} else {
				action = "send"
			}

			var description string
			if ep.isMultipleInput() {
				description = fmt.Sprintf("An array of '%s' instances to %s", inModel.GetName(), action)
				// wrapping the schema in an array to match the plural description
				ref = &openapi3.SchemaRef{
					Value: &openapi3.Schema{
						Type:  &openapi3.Types{"array"},
						Items: ref,
					},
				}
			} else {
				description = fmt.Sprintf("A '%s' instance to %s", inModel.GetName(), action)
			}

			op.RequestBody = &openapi3.RequestBodyRef{
				Value: &openapi3.RequestBody{
					Required: true,
					Content: openapi3.Content{
						"application/json": &openapi3.MediaType{
							Schema: ref,
						},
					},
					Description: description,
				},
			}

		} else {
			// === URL PARAMS INPUT ===
			params, err := paramsFromModel(schemas, inModel, openapiPath, outModel)
			if err != nil {
				return err
			}
			op.Parameters = append(op.Parameters, params...)
		}
	}

	// ---------- METHOD BINDING ----------
	switch ep.getMethod() {
	case http.MethodGet:
		pathItem.Get = op
	case http.MethodPost:
		pathItem.Post = op
	case http.MethodPut:
		pathItem.Put = op
	case http.MethodPatch:
		pathItem.Patch = op
	case http.MethodDelete:
		pathItem.Delete = op
	default:
		return FuncError("unsupported HTTP method %q", ep.getMethod())
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Utils - schemas
// ------------------------------------------------------------------------------------------------

// Nothing is duplicated in the components. The fields declared by a business object are described once, in a
// "<BusinessObject>Fields" schema, shared by all the models inheriting them. A model's schema is the composition (allOf) of
// these sets of fields, plus - if the loading config of an endpoint requires it - links to the schemas of the loaded
// relationships' targets, themselves composed the same way. Each distinct (model, loaded relationships) combination
// gets a schema once, whatever the number of endpoints using it. The loading configs being finite trees, so are the schemas.
type schemaBuilder struct {
	doc    *openapi3.T
	models map[string]*openapi3.SchemaRef // the model schemas, by signature, i.e. by model and loaded relationships
	groups map[utils.ModelName]*openapi3.SchemaRef
	enums  map[string]*openapi3.SchemaRef
}

func newSchemaBuilder(doc *openapi3.T) *schemaBuilder {
	return &schemaBuilder{
		doc:    doc,
		models: map[string]*openapi3.SchemaRef{},
		groups: map[utils.ModelName]*openapi3.SchemaRef{},
		enums:  map[string]*openapi3.SchemaRef{},
	}
}

// adds the given schema to the doc's components, with a name that's guaranteed to be unique, and returns a REF to it
func (b *schemaBuilder) addComponent(name string, schema *openapi3.Schema) *openapi3.SchemaRef {
	uniqueName := name
	for i := 2; b.doc.Components.Schemas[uniqueName] != nil; i++ {
		uniqueName = name + strconv.Itoa(i)
	}
	b.doc.Components.Schemas[uniqueName] = &openapi3.SchemaRef{Value: schema}
	return &openapi3.SchemaRef{Ref: "#/components/schemas/" + uniqueName}
}

// a loading config that loads the direct relationships of the given model, and nothing deeper
func firstLayerLoading(model IBusinessObjectModel) ILoadingConfig {
	firstLayer := []ILoadingConfig{}
	for _, relationship := range core.GetSortedValues(model.getRelationships()) {
		firstLayer = append(firstLayer, With(relationship))
	}
	return Load(model, firstLayer...)
}

// a relationship that is loaded, with the models that can be found at its other end, and how they are loaded in turn
type schemaLink struct {
	relationship *Relationship
	jsonName     string
	targets      []schemaTarget
}

type schemaTarget struct {
	model       IBusinessObjectModel
	links       []schemaLink
	polymorphic bool // if true, then the model must say who it is, through its "mdl" property
}

// jsonNameFor returns the JSON property name to use for the given property, honoring an explicit
// `json:"name"` struct tag if present (dropping any options like `,omitempty`), and falling back
// to a camelCase conversion of the property's Go field name otherwise. ok is false when the
// property is explicitly excluded from JSON via a `json:"-"` tag, in which case it should be
// skipped entirely rather than falling back to a generated name.
func jsonNameFor(prop IBusinessObjectProperty) (name string, ok bool) {
	jsonTag := prop.getTag("json")
	if jsonTag == "-" {
		return "", false
	}

	if jsonTag != "" {
		if tagName, _, _ := strings.Cut(jsonTag, ","); tagName != "" {
			return tagName, true
		}
	}

	return core.PascalToCamel(prop.GetName()), true
}

// Finds which relationships of the given model are loaded by the given loading config, recursively. A relationship that is not
// loaded is omitted from the JSON, so it has no place in the schema either.
func loadedLinks(model IBusinessObjectModel, loading ILoadingConfig) (links []schemaLink) {
	if loading == nil {
		return nil
	}

	for _, relationship := range core.GetSortedValues(model.getRelationships()) {
		jsonName, ok := jsonNameFor(relationship)
		if !ok {
			// this relationship is explicitly excluded from JSON (json:"-"), so it has no place in the schema
			continue
		}

		// relationships are matched by name, so a sub config can also apply to some of the possible targets of a polymorphic relationship
		var subLoading ILoadingConfig
		for _, sub := range loading.getRelationshipsToLoad() {
			if sub.getCurrentRelationship().GetName() == relationship.GetName() {
				subLoading = sub
				break
			}
		}
		if subLoading == nil {
			continue
		}

		link := schemaLink{relationship: relationship, jsonName: jsonName}
		for _, targetModel := range relationship.getTargetModels() {
			link.targets = append(link.targets, schemaTarget{model: targetModel, links: loadedLinks(targetModel, subLoading), polymorphic: relationship.IsPolymorphic()})
		}

		// e.g. a polymorphic relationship that no app has implemented has nothing to describe
		if len(link.targets) > 0 {
			links = append(links, link)
		}
	}

	return links
}

// what identifies a model schema: the model, whether it's a target of a polymorphic relationship, and the relationships loaded for it, recursively
func signatureOf(model IBusinessObjectModel, links []schemaLink, polymorphic bool) string {
	var signature strings.Builder
	signature.WriteString(string(model.GetName()))
	if polymorphic {
		signature.WriteString("#mdl")
	}
	for _, link := range links {
		signature.WriteString("|")
		signature.WriteString(link.relationship.GetName())
		signature.WriteString("(")
		for _, target := range link.targets {
			signature.WriteString(signatureOf(target.model, target.links, target.polymorphic))
			signature.WriteString(",")
		}
		signature.WriteString(")")
	}
	return signature.String()
}

// listing the loaded relationships in a sentence, e.g. "Owners, Company, and Members (with Permissions)"
func describeLinks(links []schemaLink) string {
	var described []string
	for _, link := range links {
		text := link.relationship.GetName()

		// what's loaded below, whatever the possible target
		var nested []schemaLink
		for _, target := range link.targets {
			nested = append(nested, target.links...)
		}
		if names := uniqueLinkNames(nested); len(names) > 0 {
			text += " (with " + joinWithAnd(names) + ")"
		}

		described = append(described, text)
	}
	return joinWithAnd(described)
}

func uniqueLinkNames(links []schemaLink) (names []string) {
	for _, link := range links {
		if name := link.relationship.GetName(); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func joinWithAnd(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	default:
		return strings.Join(items[:len(items)-1], ", ") + ", and " + items[len(items)-1]
	}
}

// getting a schema REF for the given model loaded according to the given loading config, creating the schema if needed
func (b *schemaBuilder) modelRef(model IBusinessObjectModel, loading ILoadingConfig) *openapi3.SchemaRef {
	return b.modelRefWithLinks(model, loadedLinks(model, loading), false)
}

// if polymorphic is true, then the schema also describes the "mdl" property, with the model's name as its only possible value
func (b *schemaBuilder) modelRefWithLinks(model IBusinessObjectModel, links []schemaLink, polymorphic bool) *openapi3.SchemaRef {
	signature := signatureOf(model, links, polymorphic)
	if ref, ok := b.models[signature]; ok {
		return ref
	}

	// each schema builds on the one with one less specificity - e.g. "with Mdl and Links" on "with Mdl", on "plain" - and not
	// on the sets of fields directly, so that what's shared stays shared
	var parts []*openapi3.SchemaRef
	name := string(model.GetName())
	description := modelDescription(model)
	var nameParts []string

	if polymorphic {
		nameParts = append(nameParts, "Mdl")
		description += ", as a possible target of a polymorphic relationship"
	}
	if len(links) > 0 {
		for _, link := range links {
			nameParts = append(nameParts, link.relationship.GetName())
		}
		description += ", loaded with its " + describeLinks(links)
	}

	switch {
	case len(links) > 0:
		parts = []*openapi3.SchemaRef{
			b.modelRefWithLinks(model, nil, polymorphic),
			{Value: b.schemaFromLinks(links)},
		}

	case polymorphic:
		parts = []*openapi3.SchemaRef{
			b.modelRefWithLinks(model, nil, false),
			{Value: &openapi3.Schema{
				Type: &openapi3.Types{"object"},
				Properties: openapi3.Schemas{
					polymorphicModelField: &openapi3.SchemaRef{Value: &openapi3.Schema{
						Type:        &openapi3.Types{"string"},
						Enum:        []any{string(model.GetName())},
						Description: fmt.Sprintf("Always '%s': the model of this %s, which identifies it among the possible targets of a polymorphic relationship", model.GetName(), model.getNaturalName()),
					}},
				},
				Required: []string{polymorphicModelField},
			}},
		}

	default:
		parts = b.fieldGroupRefs(model)
	}

	if len(nameParts) > 0 {
		name += "With" + strings.Join(nameParts, "And")
	}

	// no need for a new schema if all there is to describe is one shared set of fields
	if len(parts) == 1 && parts[0].Ref != "" {
		b.models[signature] = parts[0]
		return parts[0]
	}

	schema := &openapi3.Schema{Type: &openapi3.Types{"object"}, Description: description}
	if len(parts) > 0 {
		schema = &openapi3.Schema{AllOf: parts, Description: description}
	}
	b.models[signature] = b.addComponent(name, schema)

	return b.models[signature]
}

// the description of a model, whatever the way the model has been declared
func modelDescription(model IBusinessObjectModel) string {
	if description := model.getDescription(); description != "" {
		return description
	}
	return "A '" + model.getNaturalName() + "' instance"
}

// getting the REFs to the sets of fields of the given model, one per business object that declares some of them
func (b *schemaBuilder) fieldGroupRefs(model IBusinessObjectModel) (refs []*openapi3.SchemaRef) {
	fieldsByDeclarer := map[utils.ModelName][]IField{}
	for _, field := range core.GetSortedValues(model.getFields()) {
		fieldsByDeclarer[field.getDeclaringBO()] = append(fieldsByDeclarer[field.getDeclaringBO()], field)
	}

	for _, declarer := range core.GetSortedKeys(fieldsByDeclarer) {
		if _, ok := b.groups[declarer]; !ok {
			b.groups[declarer] = b.schemaFromFields(declarer, fieldsByDeclarer[declarer])
		}
		if b.groups[declarer] != nil {
			refs = append(refs, b.groups[declarer])
		}
	}

	return refs
}

// building a schema for the given fields, that are all declared by the given business object
func (b *schemaBuilder) schemaFromFields(declarer utils.ModelName, fields []IField) *openapi3.SchemaRef {
	// the descriptions must make sense for all the models sharing these fields, so they're about the declaring business object
	// (which is not necessarily a model, e.g. the base business object)
	naturalName := core.PascalToNatural(string(declarer))
	schema := &openapi3.Schema{
		Type:       &openapi3.Types{"object"},
		Properties: openapi3.Schemas{},
	}
	if declaringModel := modelFor(declarer); declaringModel != nil {
		naturalName = declaringModel.getNaturalName()
		schema.Description = "The fields declared by the " + naturalName
		if description := declaringModel.getDescription(); description != "" {
			schema.Description += ": " + description
		}
	} else {
		schema.Description = "The fields declared by the " + naturalName
	}

	for _, field := range fields {
		fieldJSONName, ok := jsonNameFor(field)
		if !ok {
			// this field is explicitly excluded from JSON (json:"-"), so it has no place in the schema
			continue
		}

		prop := b.schemaFromPrimitiveType(field, getDescriptionFromFieldWithName(field, naturalName))

		// linking this field to the schema
		schema.Properties[fieldJSONName] = prop

		// gathering the required
		if field.isMandatoryInput() {
			schema.Required = append(schema.Required, fieldJSONName)
		} else if field.isPureOutput() && field.GetName() != BoFieldID {
			// the ID is not an input to set, but it's one to provide to update an object, or to point to an existing one
			prop.Value.ReadOnly = true
		}
	}

	// nothing to share if there's no field to describe
	if len(schema.Properties) == 0 {
		return nil
	}

	return b.addComponent(string(declarer)+"Fields", schema)
}

// building a schema for the loaded relationships of the given model
func (b *schemaBuilder) schemaFromLinks(links []schemaLink) *openapi3.Schema {
	schema := &openapi3.Schema{
		Type:       &openapi3.Types{"object"},
		Properties: openapi3.Schemas{},
	}

	for _, link := range links {
		relationship := link.relationship

		// the schema for one target
		var item *openapi3.SchemaRef
		if len(link.targets) == 1 {
			item = b.modelRefWithLinks(link.targets[0].model, link.targets[0].links, link.targets[0].polymorphic)
		} else {
			item = &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"object"}}}
			mapping := map[string]openapi3.MappingRef{}
			for _, target := range link.targets {
				targetRef := b.modelRefWithLinks(target.model, target.links, target.polymorphic)
				item.Value.OneOf = append(item.Value.OneOf, targetRef)
				mapping[string(target.model.GetName())] = openapi3.MappingRef{Ref: targetRef.Ref}
			}
			item.Value.Discriminator = &openapi3.Discriminator{PropertyName: polymorphicModelField, Mapping: mapping}
		}

		// a multiple relationship is an array of such objects
		prop := item
		if relationship.IsMultiple() {
			prop = &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"array"}, Items: item}}
		} else if relationship.isPureOutput() && item.Ref != "" {
			// a REF cannot be flagged as read-only by itself
			prop = &openapi3.SchemaRef{Value: &openapi3.Schema{AllOf: openapi3.SchemaRefs{item}}}
		}

		// linking this relationship to the schema
		schema.Properties[link.jsonName] = prop

		// gathering the required
		if relationship.isMandatoryInput() {
			schema.Required = append(schema.Required, link.jsonName)
		} else if relationship.isPureOutput() {
			prop.Value.ReadOnly = true
		}
	}

	return schema
}

var notSearchParamsNames = map[string]bool{
	"ID":           true,
	"preID":        true,
	"Creation":     true,
	"Modification": true,
}

// building URL parameters from the given business object model that's associated with a SearchParamValues-derived BO
func paramsFromModel(schemas *schemaBuilder, inModel IBusinessObjectModel, path string, outModel IBusinessObjectModel) (openapi3.Parameters, Error) {
	// pathVars := extractPathVars(path)
	var out openapi3.Parameters

	for _, field := range core.GetSortedValues(inModel.getFields()) {
		if notSearchParamsNames[field.GetName()] {
			continue
		}

		schema := schemas.schemaFromPrimitiveType(field, "")
		parameter := &openapi3.Parameter{
			Name:        field.GetName(),
			In:          "query",
			Required:    field.isMandatoryInput(),
			Schema:      schema,
			Description: getDescriptionFromFieldWithModel(field, core.IfThenElse(outModel != nil, outModel, inModel)),
		}

		out = append(out, &openapi3.ParameterRef{Value: parameter})
	}

	return out, nil
}

func withDescription(schema *openapi3.Schema, description string) *openapi3.Schema {
	if schema != nil && description != "" {
		schema.Description = description
	}
	return schema
}

func getDescriptionFromFieldWithModel(field IField, model IBusinessObjectModel) string {
	return getDescriptionFromFieldWithName(field, model.getNaturalName())
}

func getDescriptionFromFieldWithName(field IField, naturalName string) string {
	desc := field.getTag("desc")
	if strings.Contains(desc, "%s") {
		desc = fmt.Sprintf(desc, naturalName)
	}
	return desc
}

// getting a REF to the shared schema of the enum type of the given field, creating it if needed
func (b *schemaBuilder) enumRef(field IField) *openapi3.SchemaRef {
	// instantiating an instance of the owner of this field
	enumOwner := field.ownerModel().NewObject()

	// this owner has a zero-value for this field, which is enough for us to do the rest
	enumVal := reflection.ValueOf(enumOwner).GetFieldValue(field.GetName())

	// controlling we do have an enum
	enum, ok := enumVal.(IEnum)
	if !ok {
		// should never happen
		core.PanicMsg("It seems field '%s' is not a proper enum (does not implement IEnum)", field.GetName())
		return nil
	}

	enumName := reflect.TypeOf(enumVal).Name()
	if ref, ok := b.enums[enumName]; ok {
		return ref
	}

	// getting all this enum's values + corresponding labels
	values := enum.Values()

	// getting only the integer values, sorted to allow diffing
	enumVals := core.GetSortedKeys(values)

	// we'll display the value-label pairs as a markdown list
	var lines []string
	for _, val := range enumVals {
		lines = append(lines, fmt.Sprintf("- `%d` = %s", val, values[val]))
	}

	b.enums[enumName] = b.addComponent(enumName, &openapi3.Schema{
		Type:        &openapi3.Types{"integer"},
		Format:      "int32",
		Enum:        core.ToAnySlice(enumVals),
		Description: "Labels associated with the possible values: \n" + strings.Join(lines, "\n"),
	})

	return b.enums[enumName]
}

// builds the schema for a primitive field; if no description is given, then the schema is just a REF to a shared one when possible
func (b *schemaBuilder) schemaFromPrimitiveType(field IField, description string) *openapi3.SchemaRef {

	switch field.getPropertyType() {

	case propertyTypeBOOL:
		return &openapi3.SchemaRef{Value: withDescription(openapi3.NewBoolSchema(), description)}

	case propertyTypeSTRING:
		return &openapi3.SchemaRef{Value: withDescription(openapi3.NewStringSchema(), description)}

	case propertyTypeINT:
		return &openapi3.SchemaRef{Value: withDescription(openapi3.NewInt32Schema(), description)}

	case propertyTypeBIGINT:
		return &openapi3.SchemaRef{Value: withDescription(openapi3.NewInt64Schema(), description)}

	case propertyTypeREAL, propertyTypeDOUBLE:
		return &openapi3.SchemaRef{Value: withDescription(openapi3.NewFloat64Schema(), description)}

	// case propertyTypeDATE:               "date", // TODO

	case propertyTypeENUM:
		enumRef := b.enumRef(field)
		if description == "" {
			return enumRef
		}

		// a REF cannot have a description by itself
		return &openapi3.SchemaRef{Value: &openapi3.Schema{AllOf: openapi3.SchemaRefs{enumRef}, Description: description}}

	case propertyTypeDATE:
		return &openapi3.SchemaRef{Value: withDescription(openapi3.NewDateTimeSchema(), description)}

	default:
		panic("Unhandled type in Open API doc generation: " + field.getPropertyType().String())
	}
}

func strPtr(s string) *string { return &s }

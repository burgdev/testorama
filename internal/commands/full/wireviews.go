package full

// wireviews.go — exported spellings of the query family's wire-view
// types (openspec add-thin-client): the e2e suites in cmd/testorama
// decode the same API documents and shared the old package-main type
// definitions. New code should use these exported names.
type (
	TestRunList    = testRunList
	TestRunFull    = testRunFull
	CaseList       = caseList
	ResultList     = resultList
	DefectList     = defectList
	MuteList       = muteList
	SuggestList    = suggestionList
	PropertyList   = propertyList
	MuteView       = muteView
	SuggestionView = suggestionView
	DefectView     = defectView
	ResultItem     = resultItem
	CaseSummary    = caseSummary
	PageInfo       = pageInfo
)

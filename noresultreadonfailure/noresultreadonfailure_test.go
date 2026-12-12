package noresultreadonfailure_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-result-read-on-failure/noresultreadonfailure"
)

// Fixtures live under testdata/src at dotted import paths, such as
// example.com/violation, so that they don't count as the standard library's.
// They make their calls to example.com/lib, which no test analyzes.

func TestAResultReadInsideTheFailureBranchIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/errorbranch")
}

func TestAResultReadBeforeTheCheckIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/beforecheck")
}

func TestAResultReadAfterAFailureBranchThatFallsThroughIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/fallsthrough")
}

func TestAResultReturnedBesideTheErrorIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/forwarded")
}

func TestAResultReadInTheElseOfAnErrNilCheckIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/errnilelse")
}

func TestAResultReadWhereOkIsFalseIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/notok")
}

func TestAClosureThatReadsAResultRunOnTheFailurePathIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/closure")
}

func TestAResultReadOnTheFailurePathInGenericCodeIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/generic")
}

func TestAResultReadOnTheFailurePathInATestFileIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/intest")
}

func TestAResultStoredOutsideALocalVariableBeforeTheCheckIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/stored")
}

func TestAResultReadAfterAFailureBranchThatReturnsPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/checked")
}

func TestAResultReadAfterAFailureBranchThatEndsTheProgramOrTestPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/fatal")
}

func TestAResultReadWhereErrIsNilPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/errnil")
}

func TestAResultReadWhereOkIsTruePasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/ok")
}

func TestAResultReadOnlyOnceAShortCircuitedCheckHasPassedPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/shortcircuit")
}

func TestAResultReadAfterASwitchThatLeavesOnTheErrorPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/switches")
}

func TestAResultReadAfterAnEarlyContinueOrBreakPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/loops")
}

func TestAResultReplacedByALaterSuccessfulCallPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/reassigned")
}

func TestAResultReplacedInTheFailureBranchAndReadAfterPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/fallback")
}

func TestTheByteCountFromTheIoContractIsReadAnywhere(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/iocount")
}

func TestAStandardLibraryResultMeaningfulBesideAFalseBoolPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/okexempt")
}

func TestAResultAssignedToTheBlankIdentifierOrBesideADroppedErrorPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/blank")
}

func TestAClosureThatReadsAResultRunOnlyOnSuccessPasses(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/closurechecked")
}

func TestReturningAWholeCallWithResultsBesideItsErrorOrOkIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "example.com/tailcall")
}

// The standard library's packages here have no comment that analysistest
// would read as a want expectation, as runtime's and time's do.
func TestTheStandardLibrarysOwnCodeIsNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noresultreadonfailure.NewAnalyzer(), "flag", "strconv")
}

// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	analyzer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/accessanalyzer/analyzer"
	archiverule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/accessanalyzer/archiverule"
	alternatecontact "github.com/upbound/provider-aws/v2/internal/controller/namespaced/account/alternatecontact"
	primarycontact "github.com/upbound/provider-aws/v2/internal/controller/namespaced/account/primarycontact"
	region "github.com/upbound/provider-aws/v2/internal/controller/namespaced/account/region"
	certificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/acm/certificate"
	certificatevalidation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/acm/certificatevalidation"
	certificateacmpca "github.com/upbound/provider-aws/v2/internal/controller/namespaced/acmpca/certificate"
	certificateauthority "github.com/upbound/provider-aws/v2/internal/controller/namespaced/acmpca/certificateauthority"
	certificateauthoritycertificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/acmpca/certificateauthoritycertificate"
	permission "github.com/upbound/provider-aws/v2/internal/controller/namespaced/acmpca/permission"
	policy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/acmpca/policy"
	registry "github.com/upbound/provider-aws/v2/internal/controller/namespaced/agentregistry/registry"
	alertmanagerdefinition "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amp/alertmanagerdefinition"
	rulegroupnamespace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amp/rulegroupnamespace"
	scraper "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amp/scraper"
	workspace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amp/workspace"
	app "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amplify/app"
	backendenvironment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amplify/backendenvironment"
	branch "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amplify/branch"
	webhook "github.com/upbound/provider-aws/v2/internal/controller/namespaced/amplify/webhook"
	account "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/account"
	apikey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/apikey"
	authorizer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/authorizer"
	basepathmapping "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/basepathmapping"
	clientcertificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/clientcertificate"
	deployment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/deployment"
	documentationpart "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/documentationpart"
	documentationversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/documentationversion"
	domainname "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/domainname"
	domainnameaccessassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/domainnameaccessassociation"
	gatewayresponse "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/gatewayresponse"
	integration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/integration"
	integrationresponse "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/integrationresponse"
	method "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/method"
	methodresponse "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/methodresponse"
	methodsettings "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/methodsettings"
	model "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/model"
	requestvalidator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/requestvalidator"
	resource "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/resource"
	restapi "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/restapi"
	restapipolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/restapipolicy"
	stage "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/stage"
	usageplan "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/usageplan"
	usageplankey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/usageplankey"
	vpclink "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigateway/vpclink"
	api "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/api"
	apimapping "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/apimapping"
	authorizerapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/authorizer"
	deploymentapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/deployment"
	domainnameapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/domainname"
	integrationapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/integration"
	integrationresponseapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/integrationresponse"
	modelapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/model"
	route "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/route"
	routeresponse "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/routeresponse"
	routingrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/routingrule"
	stageapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/stage"
	vpclinkapigatewayv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apigatewayv2/vpclink"
	policyappautoscaling "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appautoscaling/policy"
	scheduledaction "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appautoscaling/scheduledaction"
	target "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appautoscaling/target"
	application "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/application"
	configurationprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/configurationprofile"
	deploymentappconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/deployment"
	deploymentstrategy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/deploymentstrategy"
	environment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/environment"
	extension "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/extension"
	extensionassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/extensionassociation"
	hostedconfigurationversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appconfig/hostedconfigurationversion"
	flow "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appflow/flow"
	eventintegration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appintegrations/eventintegration"
	applicationapplicationinsights "github.com/upbound/provider-aws/v2/internal/controller/namespaced/applicationinsights/application"
	gatewayroute "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appmesh/gatewayroute"
	mesh "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appmesh/mesh"
	routeappmesh "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appmesh/route"
	virtualgateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appmesh/virtualgateway"
	virtualnode "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appmesh/virtualnode"
	virtualrouter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appmesh/virtualrouter"
	virtualservice "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appmesh/virtualservice"
	autoscalingconfigurationversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apprunner/autoscalingconfigurationversion"
	connection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apprunner/connection"
	observabilityconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apprunner/observabilityconfiguration"
	service "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apprunner/service"
	vpcconnector "github.com/upbound/provider-aws/v2/internal/controller/namespaced/apprunner/vpcconnector"
	directoryconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appstream/directoryconfig"
	fleet "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appstream/fleet"
	fleetstackassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appstream/fleetstackassociation"
	imagebuilder "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appstream/imagebuilder"
	stack "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appstream/stack"
	user "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appstream/user"
	userstackassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appstream/userstackassociation"
	apicache "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appsync/apicache"
	apikeyappsync "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appsync/apikey"
	datasource "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appsync/datasource"
	function "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appsync/function"
	graphqlapi "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appsync/graphqlapi"
	resolver "github.com/upbound/provider-aws/v2/internal/controller/namespaced/appsync/resolver"
	database "github.com/upbound/provider-aws/v2/internal/controller/namespaced/athena/database"
	datacatalog "github.com/upbound/provider-aws/v2/internal/controller/namespaced/athena/datacatalog"
	namedquery "github.com/upbound/provider-aws/v2/internal/controller/namespaced/athena/namedquery"
	workgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/athena/workgroup"
	attachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/attachment"
	autoscalinggroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/autoscalinggroup"
	grouptag "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/grouptag"
	launchconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/launchconfiguration"
	lifecyclehook "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/lifecyclehook"
	notification "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/notification"
	policyautoscaling "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/policy"
	schedule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscaling/schedule"
	scalingplan "github.com/upbound/provider-aws/v2/internal/controller/namespaced/autoscalingplans/scalingplan"
	framework "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/framework"
	globalsettings "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/globalsettings"
	logicallyairgappedvault "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/logicallyairgappedvault"
	plan "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/plan"
	regionsettings "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/regionsettings"
	reportplan "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/reportplan"
	selection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/selection"
	vault "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/vault"
	vaultlockconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/vaultlockconfiguration"
	vaultnotifications "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/vaultnotifications"
	vaultpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/backup/vaultpolicy"
	computeenvironment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/batch/computeenvironment"
	jobdefinition "github.com/upbound/provider-aws/v2/internal/controller/namespaced/batch/jobdefinition"
	jobqueue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/batch/jobqueue"
	schedulingpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/batch/schedulingpolicy"
	custommodel "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/custommodel"
	evaluationjob "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/evaluationjob"
	foundationmodelagreement "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/foundationmodelagreement"
	guardrail "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/guardrail"
	guardrailversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/guardrailversion"
	inferenceprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/inferenceprofile"
	modelinvocationjob "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/modelinvocationjob"
	modelinvocationloggingconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/modelinvocationloggingconfiguration"
	provisionedmodelthroughput "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/provisionedmodelthroughput"
	usecaseformodelaccess "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrock/usecaseformodelaccess"
	agent "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagent/agent"
	agentknowledgebaseassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagent/agentknowledgebaseassociation"
	datasourcebedrockagent "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagent/datasource"
	flowbedrockagent "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagent/flow"
	knowledgebase "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagent/knowledgebase"
	prompt "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagent/prompt"
	agentruntime "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/agentruntime"
	agentruntimeendpoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/agentruntimeendpoint"
	apikeycredentialprovider "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/apikeycredentialprovider"
	browser "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/browser"
	browserprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/browserprofile"
	codeinterpreter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/codeinterpreter"
	evaluator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/evaluator"
	gateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/gateway"
	gatewayrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/gatewayrule"
	gatewaytarget "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/gatewaytarget"
	harness "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/harness"
	memory "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/memory"
	memorystrategy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/memorystrategy"
	oauth2credentialprovider "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/oauth2credentialprovider"
	onlineevaluationconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/onlineevaluationconfig"
	policybedrockagentcore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/policy"
	policyengine "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/policyengine"
	resourcepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/resourcepolicy"
	tokenvaultcmk "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/tokenvaultcmk"
	workloadidentity "github.com/upbound/provider-aws/v2/internal/controller/namespaced/bedrockagentcore/workloadidentity"
	budget "github.com/upbound/provider-aws/v2/internal/controller/namespaced/budgets/budget"
	budgetaction "github.com/upbound/provider-aws/v2/internal/controller/namespaced/budgets/budgetaction"
	anomalymonitor "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ce/anomalymonitor"
	voiceconnector "github.com/upbound/provider-aws/v2/internal/controller/namespaced/chime/voiceconnector"
	voiceconnectorgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/chime/voiceconnectorgroup"
	voiceconnectorlogging "github.com/upbound/provider-aws/v2/internal/controller/namespaced/chime/voiceconnectorlogging"
	voiceconnectororigination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/chime/voiceconnectororigination"
	voiceconnectorstreaming "github.com/upbound/provider-aws/v2/internal/controller/namespaced/chime/voiceconnectorstreaming"
	voiceconnectortermination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/chime/voiceconnectortermination"
	voiceconnectorterminationcredentials "github.com/upbound/provider-aws/v2/internal/controller/namespaced/chime/voiceconnectorterminationcredentials"
	environmentec2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloud9/environmentec2"
	environmentmembership "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloud9/environmentmembership"
	resourcecloudcontrol "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudcontrol/resource"
	stackcloudformation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudformation/stack"
	stackset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudformation/stackset"
	stacksetinstance "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudformation/stacksetinstance"
	anycastiplist "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/anycastiplist"
	cachepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/cachepolicy"
	distribution "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/distribution"
	fieldlevelencryptionconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/fieldlevelencryptionconfig"
	fieldlevelencryptionprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/fieldlevelencryptionprofile"
	functioncloudfront "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/function"
	keygroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/keygroup"
	keyvaluestore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/keyvaluestore"
	monitoringsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/monitoringsubscription"
	originaccesscontrol "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/originaccesscontrol"
	originaccessidentity "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/originaccessidentity"
	originrequestpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/originrequestpolicy"
	publickey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/publickey"
	realtimelogconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/realtimelogconfig"
	responseheaderspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/responseheaderspolicy"
	vpcorigin "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/vpcorigin"
	domain "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudsearch/domain"
	domainserviceaccesspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudsearch/domainserviceaccesspolicy"
	eventdatastore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudtrail/eventdatastore"
	trail "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudtrail/trail"
	compositealarm "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatch/compositealarm"
	dashboard "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatch/dashboard"
	metricalarm "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatch/metricalarm"
	metricstream "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatch/metricstream"
	apidestination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/apidestination"
	archive "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/archive"
	bus "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/bus"
	buspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/buspolicy"
	connectioncloudwatchevents "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/connection"
	permissioncloudwatchevents "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/permission"
	rule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/rule"
	targetcloudwatchevents "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchevents/target"
	accountpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/accountpolicy"
	definition "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/definition"
	delivery "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/delivery"
	deliverydestination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/deliverydestination"
	deliverydestinationpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/deliverydestinationpolicy"
	deliverysource "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/deliverysource"
	destination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/destination"
	destinationpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/destinationpolicy"
	group "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/group"
	metricfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/metricfilter"
	resourcepolicycloudwatchlogs "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/resourcepolicy"
	stream "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/stream"
	subscriptionfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudwatchlogs/subscriptionfilter"
	domaincodeartifact "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codeartifact/domain"
	domainpermissionspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codeartifact/domainpermissionspolicy"
	repository "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codeartifact/repository"
	repositorypermissionspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codeartifact/repositorypermissionspolicy"
	project "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codebuild/project"
	reportgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codebuild/reportgroup"
	sourcecredential "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codebuild/sourcecredential"
	webhookcodebuild "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codebuild/webhook"
	approvalruletemplate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codecommit/approvalruletemplate"
	approvalruletemplateassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codecommit/approvalruletemplateassociation"
	repositorycodecommit "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codecommit/repository"
	trigger "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codecommit/trigger"
	profilinggroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codeguruprofiler/profilinggroup"
	codepipeline "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codepipeline/codepipeline"
	customactiontype "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codepipeline/customactiontype"
	webhookcodepipeline "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codepipeline/webhook"
	connectioncodestarconnections "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codestarconnections/connection"
	host "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codestarconnections/host"
	notificationrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/codestarnotifications/notificationrule"
	cognitoidentitypoolproviderprincipaltag "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidentity/cognitoidentitypoolproviderprincipaltag"
	pool "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidentity/pool"
	poolrolesattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidentity/poolrolesattachment"
	identityprovider "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/identityprovider"
	logdeliveryconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/logdeliveryconfiguration"
	resourceserver "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/resourceserver"
	riskconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/riskconfiguration"
	usercognitoidp "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/user"
	usergroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/usergroup"
	useringroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/useringroup"
	userpool "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/userpool"
	userpoolclient "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/userpoolclient"
	userpooldomain "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/userpooldomain"
	userpooluicustomization "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cognitoidp/userpooluicustomization"
	awsconfigurationrecorderstatus "github.com/upbound/provider-aws/v2/internal/controller/namespaced/configservice/awsconfigurationrecorderstatus"
	configrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/configservice/configrule"
	configurationaggregator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/configservice/configurationaggregator"
	configurationrecorder "github.com/upbound/provider-aws/v2/internal/controller/namespaced/configservice/configurationrecorder"
	conformancepack "github.com/upbound/provider-aws/v2/internal/controller/namespaced/configservice/conformancepack"
	deliverychannel "github.com/upbound/provider-aws/v2/internal/controller/namespaced/configservice/deliverychannel"
	remediationconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/configservice/remediationconfiguration"
	botassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/botassociation"
	contactflow "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/contactflow"
	contactflowmodule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/contactflowmodule"
	hoursofoperation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/hoursofoperation"
	instance "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/instance"
	instancestorageconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/instancestorageconfig"
	lambdafunctionassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/lambdafunctionassociation"
	phonenumber "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/phonenumber"
	queue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/queue"
	quickconnect "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/quickconnect"
	routingprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/routingprofile"
	securityprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/securityprofile"
	userconnect "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/user"
	userhierarchystructure "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/userhierarchystructure"
	vocabulary "github.com/upbound/provider-aws/v2/internal/controller/namespaced/connect/vocabulary"
	reportdefinition "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cur/reportdefinition"
	dataset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dataexchange/dataset"
	revision "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dataexchange/revision"
	pipeline "github.com/upbound/provider-aws/v2/internal/controller/namespaced/datapipeline/pipeline"
	locations3 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/datasync/locations3"
	task "github.com/upbound/provider-aws/v2/internal/controller/namespaced/datasync/task"
	cluster "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dax/cluster"
	parametergroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dax/parametergroup"
	subnetgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dax/subnetgroup"
	appdeploy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/deploy/app"
	deploymentconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/deploy/deploymentconfig"
	deploymentgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/deploy/deploymentgroup"
	graph "github.com/upbound/provider-aws/v2/internal/controller/namespaced/detective/graph"
	invitationaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/detective/invitationaccepter"
	member "github.com/upbound/provider-aws/v2/internal/controller/namespaced/detective/member"
	devicepool "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devicefarm/devicepool"
	instanceprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devicefarm/instanceprofile"
	networkprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devicefarm/networkprofile"
	projectdevicefarm "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devicefarm/project"
	testgridproject "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devicefarm/testgridproject"
	upload "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devicefarm/upload"
	agentspace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devopsagent/agentspace"
	asset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devopsagent/asset"
	association "github.com/upbound/provider-aws/v2/internal/controller/namespaced/devopsagent/association"
	bgppeer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/bgppeer"
	connectiondirectconnect "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/connection"
	connectionassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/connectionassociation"
	gatewaydirectconnect "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/gateway"
	gatewayassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/gatewayassociation"
	gatewayassociationproposal "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/gatewayassociationproposal"
	hostedprivatevirtualinterface "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/hostedprivatevirtualinterface"
	hostedprivatevirtualinterfaceaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/hostedprivatevirtualinterfaceaccepter"
	hostedpublicvirtualinterface "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/hostedpublicvirtualinterface"
	hostedpublicvirtualinterfaceaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/hostedpublicvirtualinterfaceaccepter"
	hostedtransitvirtualinterface "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/hostedtransitvirtualinterface"
	hostedtransitvirtualinterfaceaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/hostedtransitvirtualinterfaceaccepter"
	lag "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/lag"
	privatevirtualinterface "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/privatevirtualinterface"
	publicvirtualinterface "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/publicvirtualinterface"
	transitvirtualinterface "github.com/upbound/provider-aws/v2/internal/controller/namespaced/directconnect/transitvirtualinterface"
	lifecyclepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dlm/lifecyclepolicy"
	certificatedms "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dms/certificate"
	endpoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dms/endpoint"
	eventsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dms/eventsubscription"
	replicationinstance "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dms/replicationinstance"
	replicationsubnetgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dms/replicationsubnetgroup"
	replicationtask "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dms/replicationtask"
	s3endpoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dms/s3endpoint"
	clusterdocdb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/docdb/cluster"
	clusterinstance "github.com/upbound/provider-aws/v2/internal/controller/namespaced/docdb/clusterinstance"
	clusterparametergroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/docdb/clusterparametergroup"
	clustersnapshot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/docdb/clustersnapshot"
	eventsubscriptiondocdb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/docdb/eventsubscription"
	globalcluster "github.com/upbound/provider-aws/v2/internal/controller/namespaced/docdb/globalcluster"
	subnetgroupdocdb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/docdb/subnetgroup"
	conditionalforwarder "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ds/conditionalforwarder"
	directory "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ds/directory"
	shareddirectory "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ds/shareddirectory"
	clusterdsql "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dsql/cluster"
	clusterpeering "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dsql/clusterpeering"
	contributorinsights "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/contributorinsights"
	globaltable "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/globaltable"
	kinesisstreamingdestination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/kinesisstreamingdestination"
	resourcepolicydynamodb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/resourcepolicy"
	table "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/table"
	tableitem "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/tableitem"
	tablereplica "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/tablereplica"
	tag "github.com/upbound/provider-aws/v2/internal/controller/namespaced/dynamodb/tag"
	ami "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/ami"
	amicopy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/amicopy"
	amilaunchpermission "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/amilaunchpermission"
	availabilityzonegroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/availabilityzonegroup"
	capacityblockreservation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/capacityblockreservation"
	capacityreservation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/capacityreservation"
	carriergateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/carriergateway"
	customergateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/customergateway"
	defaultnetworkacl "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/defaultnetworkacl"
	defaultroutetable "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/defaultroutetable"
	defaultsecuritygroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/defaultsecuritygroup"
	defaultsubnet "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/defaultsubnet"
	defaultvpc "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/defaultvpc"
	defaultvpcdhcpoptions "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/defaultvpcdhcpoptions"
	ebsdefaultkmskey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/ebsdefaultkmskey"
	ebsencryptionbydefault "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/ebsencryptionbydefault"
	ebssnapshot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/ebssnapshot"
	ebssnapshotcopy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/ebssnapshotcopy"
	ebssnapshotimport "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/ebssnapshotimport"
	ebsvolume "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/ebsvolume"
	egressonlyinternetgateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/egressonlyinternetgateway"
	eip "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/eip"
	eipassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/eipassociation"
	fleetec2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/fleet"
	flowlog "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/flowlog"
	hostec2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/host"
	instanceec2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/instance"
	instancestate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/instancestate"
	internetgateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/internetgateway"
	keypair "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/keypair"
	launchtemplate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/launchtemplate"
	mainroutetableassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/mainroutetableassociation"
	managedprefixlist "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/managedprefixlist"
	managedprefixlistentry "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/managedprefixlistentry"
	natgateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/natgateway"
	networkacl "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/networkacl"
	networkaclrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/networkaclrule"
	networkinsightsanalysis "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/networkinsightsanalysis"
	networkinsightspath "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/networkinsightspath"
	networkinterface "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/networkinterface"
	networkinterfaceattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/networkinterfaceattachment"
	networkinterfacesgattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/networkinterfacesgattachment"
	placementgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/placementgroup"
	routeec2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/route"
	routetable "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/routetable"
	routetableassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/routetableassociation"
	securitygroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/securitygroup"
	securitygroupegressrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/securitygroupegressrule"
	securitygroupingressrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/securitygroupingressrule"
	securitygrouprule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/securitygrouprule"
	serialconsoleaccess "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/serialconsoleaccess"
	snapshotcreatevolumepermission "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/snapshotcreatevolumepermission"
	spotdatafeedsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/spotdatafeedsubscription"
	spotfleetrequest "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/spotfleetrequest"
	spotinstancerequest "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/spotinstancerequest"
	subnet "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/subnet"
	subnetcidrreservation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/subnetcidrreservation"
	tagec2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/tag"
	trafficmirrorfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/trafficmirrorfilter"
	trafficmirrorfilterrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/trafficmirrorfilterrule"
	transitgateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgateway"
	transitgatewayconnect "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayconnect"
	transitgatewayconnectpeer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayconnectpeer"
	transitgatewaymulticastdomain "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewaymulticastdomain"
	transitgatewaymulticastdomainassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewaymulticastdomainassociation"
	transitgatewaymulticastgroupmember "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewaymulticastgroupmember"
	transitgatewaymulticastgroupsource "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewaymulticastgroupsource"
	transitgatewaypeeringattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewaypeeringattachment"
	transitgatewaypeeringattachmentaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewaypeeringattachmentaccepter"
	transitgatewaypolicytable "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewaypolicytable"
	transitgatewayprefixlistreference "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayprefixlistreference"
	transitgatewayroute "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayroute"
	transitgatewayroutetable "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayroutetable"
	transitgatewayroutetableassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayroutetableassociation"
	transitgatewayroutetablepropagation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayroutetablepropagation"
	transitgatewayvpcattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayvpcattachment"
	transitgatewayvpcattachmentaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/transitgatewayvpcattachmentaccepter"
	volumeattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/volumeattachment"
	vpc "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpc"
	vpcdhcpoptions "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcdhcpoptions"
	vpcdhcpoptionsassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcdhcpoptionsassociation"
	vpcendpoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpoint"
	vpcendpointconnectionaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpointconnectionaccepter"
	vpcendpointconnectionnotification "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpointconnectionnotification"
	vpcendpointroutetableassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpointroutetableassociation"
	vpcendpointsecuritygroupassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpointsecuritygroupassociation"
	vpcendpointservice "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpointservice"
	vpcendpointserviceallowedprincipal "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpointserviceallowedprincipal"
	vpcendpointsubnetassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcendpointsubnetassociation"
	vpcipam "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcipam"
	vpcipampool "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcipampool"
	vpcipampoolcidr "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcipampoolcidr"
	vpcipampoolcidrallocation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcipampoolcidrallocation"
	vpcipamscope "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcipamscope"
	vpcipv4cidrblockassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcipv4cidrblockassociation"
	vpcipv6cidrblockassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcipv6cidrblockassociation"
	vpcpeeringconnection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcpeeringconnection"
	vpcpeeringconnectionaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcpeeringconnectionaccepter"
	vpcpeeringconnectionoptions "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpcpeeringconnectionoptions"
	vpnconnection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpnconnection"
	vpnconnectionroute "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpnconnectionroute"
	vpngateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpngateway"
	vpngatewayattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpngatewayattachment"
	vpngatewayroutepropagation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ec2/vpngatewayroutepropagation"
	lifecyclepolicyecr "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/lifecyclepolicy"
	pullthroughcacherule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/pullthroughcacherule"
	registrypolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/registrypolicy"
	registryscanningconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/registryscanningconfiguration"
	replicationconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/replicationconfiguration"
	repositoryecr "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/repository"
	repositorycreationtemplate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/repositorycreationtemplate"
	repositorypolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecr/repositorypolicy"
	repositoryecrpublic "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecrpublic/repository"
	repositorypolicyecrpublic "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecrpublic/repositorypolicy"
	accountsettingdefault "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecs/accountsettingdefault"
	capacityprovider "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecs/capacityprovider"
	clusterecs "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecs/cluster"
	clustercapacityproviders "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecs/clustercapacityproviders"
	serviceecs "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecs/service"
	taskdefinition "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ecs/taskdefinition"
	accesspoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/efs/accesspoint"
	backuppolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/efs/backuppolicy"
	filesystem "github.com/upbound/provider-aws/v2/internal/controller/namespaced/efs/filesystem"
	filesystempolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/efs/filesystempolicy"
	mounttarget "github.com/upbound/provider-aws/v2/internal/controller/namespaced/efs/mounttarget"
	replicationconfigurationefs "github.com/upbound/provider-aws/v2/internal/controller/namespaced/efs/replicationconfiguration"
	accessentry "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/accessentry"
	accesspolicyassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/accesspolicyassociation"
	addon "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/addon"
	capability "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/capability"
	clustereks "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/cluster"
	clusterauth "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/clusterauth"
	fargateprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/fargateprofile"
	identityproviderconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/identityproviderconfig"
	nodegroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/nodegroup"
	podidentityassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/eks/podidentityassociation"
	clusterelasticache "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/cluster"
	globalreplicationgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/globalreplicationgroup"
	parametergroupelasticache "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/parametergroup"
	replicationgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/replicationgroup"
	serverlesscache "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/serverlesscache"
	subnetgroupelasticache "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/subnetgroup"
	userelasticache "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/user"
	usergroupelasticache "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticache/usergroup"
	applicationelasticbeanstalk "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticbeanstalk/application"
	applicationversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticbeanstalk/applicationversion"
	configurationtemplate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticbeanstalk/configurationtemplate"
	domainelasticsearch "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticsearch/domain"
	domainpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticsearch/domainpolicy"
	domainsamloptions "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elasticsearch/domainsamloptions"
	pipelineelastictranscoder "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elastictranscoder/pipeline"
	preset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elastictranscoder/preset"
	appcookiestickinesspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/appcookiestickinesspolicy"
	attachmentelb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/attachment"
	backendserverpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/backendserverpolicy"
	elb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/elb"
	lbcookiestickinesspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/lbcookiestickinesspolicy"
	lbsslnegotiationpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/lbsslnegotiationpolicy"
	listenerpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/listenerpolicy"
	policyelb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/policy"
	proxyprotocolpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elb/proxyprotocolpolicy"
	lb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elbv2/lb"
	lblistener "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elbv2/lblistener"
	lblistenercertificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elbv2/lblistenercertificate"
	lblistenerrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elbv2/lblistenerrule"
	lbtargetgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elbv2/lbtargetgroup"
	lbtargetgroupattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elbv2/lbtargetgroupattachment"
	lbtruststore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/elbv2/lbtruststore"
	securityconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/emr/securityconfiguration"
	virtualcluster "github.com/upbound/provider-aws/v2/internal/controller/namespaced/emrcontainers/virtualcluster"
	applicationemrserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/emrserverless/application"
	feature "github.com/upbound/provider-aws/v2/internal/controller/namespaced/evidently/feature"
	projectevidently "github.com/upbound/provider-aws/v2/internal/controller/namespaced/evidently/project"
	segment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/evidently/segment"
	deliverystream "github.com/upbound/provider-aws/v2/internal/controller/namespaced/firehose/deliverystream"
	experimenttemplate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fis/experimenttemplate"
	backup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fsx/backup"
	datarepositoryassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fsx/datarepositoryassociation"
	lustrefilesystem "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fsx/lustrefilesystem"
	ontapfilesystem "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fsx/ontapfilesystem"
	ontapstoragevirtualmachine "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fsx/ontapstoragevirtualmachine"
	ontapvolume "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fsx/ontapvolume"
	windowsfilesystem "github.com/upbound/provider-aws/v2/internal/controller/namespaced/fsx/windowsfilesystem"
	alias "github.com/upbound/provider-aws/v2/internal/controller/namespaced/gamelift/alias"
	build "github.com/upbound/provider-aws/v2/internal/controller/namespaced/gamelift/build"
	fleetgamelift "github.com/upbound/provider-aws/v2/internal/controller/namespaced/gamelift/fleet"
	gamesessionqueue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/gamelift/gamesessionqueue"
	script "github.com/upbound/provider-aws/v2/internal/controller/namespaced/gamelift/script"
	vaultglacier "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glacier/vault"
	vaultlock "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glacier/vaultlock"
	accelerator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/globalaccelerator/accelerator"
	endpointgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/globalaccelerator/endpointgroup"
	listener "github.com/upbound/provider-aws/v2/internal/controller/namespaced/globalaccelerator/listener"
	catalogdatabase "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/catalogdatabase"
	catalogtable "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/catalogtable"
	catalogtableoptimizer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/catalogtableoptimizer"
	classifier "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/classifier"
	connectionglue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/connection"
	crawler "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/crawler"
	datacatalogencryptionsettings "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/datacatalogencryptionsettings"
	job "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/job"
	registryglue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/registry"
	resourcepolicyglue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/resourcepolicy"
	schema "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/schema"
	securityconfigurationglue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/securityconfiguration"
	triggerglue "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/trigger"
	userdefinedfunction "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/userdefinedfunction"
	workflow "github.com/upbound/provider-aws/v2/internal/controller/namespaced/glue/workflow"
	licenseassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/grafana/licenseassociation"
	roleassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/grafana/roleassociation"
	workspacegrafana "github.com/upbound/provider-aws/v2/internal/controller/namespaced/grafana/workspace"
	workspaceapikey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/grafana/workspaceapikey"
	workspacesamlconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/grafana/workspacesamlconfiguration"
	workspaceserviceaccount "github.com/upbound/provider-aws/v2/internal/controller/namespaced/grafana/workspaceserviceaccount"
	workspaceserviceaccounttoken "github.com/upbound/provider-aws/v2/internal/controller/namespaced/grafana/workspaceserviceaccounttoken"
	detector "github.com/upbound/provider-aws/v2/internal/controller/namespaced/guardduty/detector"
	filter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/guardduty/filter"
	malwareprotectionplan "github.com/upbound/provider-aws/v2/internal/controller/namespaced/guardduty/malwareprotectionplan"
	memberguardduty "github.com/upbound/provider-aws/v2/internal/controller/namespaced/guardduty/member"
	accesskey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/accesskey"
	accountalias "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/accountalias"
	accountpasswordpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/accountpasswordpolicy"
	groupiam "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/group"
	groupmembership "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/groupmembership"
	grouppolicyattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/grouppolicyattachment"
	instanceprofileiam "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/instanceprofile"
	openidconnectprovider "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/openidconnectprovider"
	policyiam "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/policy"
	role "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/role"
	rolepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/rolepolicy"
	rolepolicyattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/rolepolicyattachment"
	samlprovider "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/samlprovider"
	servercertificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/servercertificate"
	servicelinkedrole "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/servicelinkedrole"
	servicespecificcredential "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/servicespecificcredential"
	signingcertificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/signingcertificate"
	useriam "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/user"
	usergroupmembership "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/usergroupmembership"
	userloginprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/userloginprofile"
	userpolicyattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/userpolicyattachment"
	usersshkey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/usersshkey"
	virtualmfadevice "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iam/virtualmfadevice"
	groupidentitystore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/identitystore/group"
	groupmembershipidentitystore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/identitystore/groupmembership"
	useridentitystore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/identitystore/user"
	component "github.com/upbound/provider-aws/v2/internal/controller/namespaced/imagebuilder/component"
	containerrecipe "github.com/upbound/provider-aws/v2/internal/controller/namespaced/imagebuilder/containerrecipe"
	distributionconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/imagebuilder/distributionconfiguration"
	image "github.com/upbound/provider-aws/v2/internal/controller/namespaced/imagebuilder/image"
	imagepipeline "github.com/upbound/provider-aws/v2/internal/controller/namespaced/imagebuilder/imagepipeline"
	imagerecipe "github.com/upbound/provider-aws/v2/internal/controller/namespaced/imagebuilder/imagerecipe"
	infrastructureconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/imagebuilder/infrastructureconfiguration"
	assessmenttarget "github.com/upbound/provider-aws/v2/internal/controller/namespaced/inspector/assessmenttarget"
	assessmenttemplate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/inspector/assessmenttemplate"
	resourcegroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/inspector/resourcegroup"
	enabler "github.com/upbound/provider-aws/v2/internal/controller/namespaced/inspector2/enabler"
	authorizeriot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/authorizer"
	certificateiot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/certificate"
	domainconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/domainconfiguration"
	indexingconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/indexingconfiguration"
	loggingoptions "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/loggingoptions"
	policyiot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/policy"
	policyattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/policyattachment"
	provisioningtemplate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/provisioningtemplate"
	rolealias "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/rolealias"
	thing "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/thing"
	thinggroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/thinggroup"
	thinggroupmembership "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/thinggroupmembership"
	thingprincipalattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/thingprincipalattachment"
	thingtype "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/thingtype"
	topicrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/topicrule"
	topicruledestination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/iot/topicruledestination"
	channel "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ivs/channel"
	recordingconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ivs/recordingconfiguration"
	clusterkafka "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/cluster"
	clusterpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/clusterpolicy"
	configuration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/configuration"
	replicator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/replicator"
	scramsecretassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/scramsecretassociation"
	serverlesscluster "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/serverlesscluster"
	singlescramsecretassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/singlescramsecretassociation"
	vpcconnection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafka/vpcconnection"
	connector "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafkaconnect/connector"
	customplugin "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafkaconnect/customplugin"
	workerconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kafkaconnect/workerconfiguration"
	datasourcekendra "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kendra/datasource"
	experience "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kendra/experience"
	index "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kendra/index"
	querysuggestionsblocklist "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kendra/querysuggestionsblocklist"
	thesaurus "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kendra/thesaurus"
	keyspace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/keyspaces/keyspace"
	tablekeyspaces "github.com/upbound/provider-aws/v2/internal/controller/namespaced/keyspaces/table"
	streamkinesis "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kinesis/stream"
	streamconsumer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kinesis/streamconsumer"
	applicationkinesisanalytics "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kinesisanalytics/application"
	applicationkinesisanalyticsv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kinesisanalyticsv2/application"
	applicationsnapshot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kinesisanalyticsv2/applicationsnapshot"
	streamkinesisvideo "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kinesisvideo/stream"
	aliaskms "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kms/alias"
	ciphertext "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kms/ciphertext"
	externalkey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kms/externalkey"
	grant "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kms/grant"
	key "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kms/key"
	replicaexternalkey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kms/replicaexternalkey"
	replicakey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/kms/replicakey"
	datacellsfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/datacellsfilter"
	datalakesettings "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/datalakesettings"
	identitycenterconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/identitycenterconfiguration"
	lftag "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/lftag"
	lftagexpression "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/lftagexpression"
	optin "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/optin"
	permissions "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/permissions"
	resourcelakeformation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/resource"
	resourcelftagattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/resourcelftagattachment"
	resourcelftags "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/resourcelftags"
	aliaslambda "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/alias"
	codesigningconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/codesigningconfig"
	eventsourcemapping "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/eventsourcemapping"
	functionlambda "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/function"
	functioneventinvokeconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/functioneventinvokeconfig"
	functionurl "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/functionurl"
	invocation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/invocation"
	layerversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/layerversion"
	layerversionpermission "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/layerversionpermission"
	permissionlambda "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/permission"
	provisionedconcurrencyconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/provisionedconcurrencyconfig"
	runtimemanagementconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambda/runtimemanagementconfig"
	networkconnector "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambdacore/networkconnector"
	imagelambdamicrovms "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambdamicrovms/image"
	microvm "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lambdamicrovms/microvm"
	bot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lexmodels/bot"
	botalias "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lexmodels/botalias"
	intent "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lexmodels/intent"
	slottype "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lexmodels/slottype"
	associationlicensemanager "github.com/upbound/provider-aws/v2/internal/controller/namespaced/licensemanager/association"
	licenseconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/licensemanager/licenseconfiguration"
	bucket "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/bucket"
	certificatelightsail "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/certificate"
	containerservice "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/containerservice"
	disk "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/disk"
	diskattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/diskattachment"
	domainlightsail "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/domain"
	domainentry "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/domainentry"
	instancelightsail "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/instance"
	instancepublicports "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/instancepublicports"
	keypairlightsail "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/keypair"
	lblightsail "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/lb"
	lbattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/lbattachment"
	lbcertificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/lbcertificate"
	lbstickinesspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/lbstickinesspolicy"
	staticip "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/staticip"
	staticipattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lightsail/staticipattachment"
	geofencecollection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/location/geofencecollection"
	placeindex "github.com/upbound/provider-aws/v2/internal/controller/namespaced/location/placeindex"
	routecalculator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/location/routecalculator"
	tracker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/location/tracker"
	trackerassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/location/trackerassociation"
	accountmacie2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/macie2/account"
	classificationjob "github.com/upbound/provider-aws/v2/internal/controller/namespaced/macie2/classificationjob"
	customdataidentifier "github.com/upbound/provider-aws/v2/internal/controller/namespaced/macie2/customdataidentifier"
	findingsfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/macie2/findingsfilter"
	invitationacceptermacie2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/macie2/invitationaccepter"
	membermacie2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/macie2/member"
	queuemediaconvert "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mediaconvert/queue"
	channelmedialive "github.com/upbound/provider-aws/v2/internal/controller/namespaced/medialive/channel"
	input "github.com/upbound/provider-aws/v2/internal/controller/namespaced/medialive/input"
	inputsecuritygroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/medialive/inputsecuritygroup"
	multiplex "github.com/upbound/provider-aws/v2/internal/controller/namespaced/medialive/multiplex"
	channelmediapackage "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mediapackage/channel"
	container "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mediastore/container"
	containerpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mediastore/containerpolicy"
	acl "github.com/upbound/provider-aws/v2/internal/controller/namespaced/memorydb/acl"
	clustermemorydb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/memorydb/cluster"
	multiregioncluster "github.com/upbound/provider-aws/v2/internal/controller/namespaced/memorydb/multiregioncluster"
	parametergroupmemorydb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/memorydb/parametergroup"
	snapshot "github.com/upbound/provider-aws/v2/internal/controller/namespaced/memorydb/snapshot"
	subnetgroupmemorydb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/memorydb/subnetgroup"
	usermemorydb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/memorydb/user"
	broker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mq/broker"
	configurationmq "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mq/configuration"
	usermq "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mq/user"
	environmentmwaa "github.com/upbound/provider-aws/v2/internal/controller/namespaced/mwaa/environment"
	clusterneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/cluster"
	clusterendpoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/clusterendpoint"
	clusterinstanceneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/clusterinstance"
	clusterparametergroupneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/clusterparametergroup"
	clustersnapshotneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/clustersnapshot"
	eventsubscriptionneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/eventsubscription"
	globalclusterneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/globalcluster"
	parametergroupneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/parametergroup"
	subnetgroupneptune "github.com/upbound/provider-aws/v2/internal/controller/namespaced/neptune/subnetgroup"
	containerassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkfirewall/containerassociation"
	firewall "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkfirewall/firewall"
	firewallpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkfirewall/firewallpolicy"
	loggingconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkfirewall/loggingconfiguration"
	rulegroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkfirewall/rulegroup"
	attachmentaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/attachmentaccepter"
	connectattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/connectattachment"
	connectionnetworkmanager "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/connection"
	corenetwork "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/corenetwork"
	customergatewayassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/customergatewayassociation"
	device "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/device"
	globalnetwork "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/globalnetwork"
	link "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/link"
	linkassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/linkassociation"
	site "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/site"
	transitgatewayconnectpeerassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/transitgatewayconnectpeerassociation"
	transitgatewayregistration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/transitgatewayregistration"
	vpcattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmanager/vpcattachment"
	monitor "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmonitor/monitor"
	probe "github.com/upbound/provider-aws/v2/internal/controller/namespaced/networkmonitor/probe"
	linkoam "github.com/upbound/provider-aws/v2/internal/controller/namespaced/oam/link"
	sink "github.com/upbound/provider-aws/v2/internal/controller/namespaced/oam/sink"
	sinkpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/oam/sinkpolicy"
	authorizevpcendpointaccess "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearch/authorizevpcendpointaccess"
	domainopensearch "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearch/domain"
	domainpolicyopensearch "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearch/domainpolicy"
	domainsamloptionsopensearch "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearch/domainsamloptions"
	vpcendpointopensearch "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearch/vpcendpoint"
	accesspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearchserverless/accesspolicy"
	collection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearchserverless/collection"
	collectiongroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearchserverless/collectiongroup"
	lifecyclepolicyopensearchserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearchserverless/lifecyclepolicy"
	securityconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearchserverless/securityconfig"
	securitypolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearchserverless/securitypolicy"
	vpcendpointopensearchserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/opensearchserverless/vpcendpoint"
	accountorganizations "github.com/upbound/provider-aws/v2/internal/controller/namespaced/organizations/account"
	delegatedadministrator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/organizations/delegatedadministrator"
	organization "github.com/upbound/provider-aws/v2/internal/controller/namespaced/organizations/organization"
	organizationalunit "github.com/upbound/provider-aws/v2/internal/controller/namespaced/organizations/organizationalunit"
	policyorganizations "github.com/upbound/provider-aws/v2/internal/controller/namespaced/organizations/policy"
	policyattachmentorganizations "github.com/upbound/provider-aws/v2/internal/controller/namespaced/organizations/policyattachment"
	pipelineosis "github.com/upbound/provider-aws/v2/internal/controller/namespaced/osis/pipeline"
	apppinpoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/pinpoint/app"
	smschannel "github.com/upbound/provider-aws/v2/internal/controller/namespaced/pinpoint/smschannel"
	pipe "github.com/upbound/provider-aws/v2/internal/controller/namespaced/pipes/pipe"
	providerconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/providerconfig"
	ledger "github.com/upbound/provider-aws/v2/internal/controller/namespaced/qldb/ledger"
	streamqldb "github.com/upbound/provider-aws/v2/internal/controller/namespaced/qldb/stream"
	groupquicksight "github.com/upbound/provider-aws/v2/internal/controller/namespaced/quicksight/group"
	userquicksight "github.com/upbound/provider-aws/v2/internal/controller/namespaced/quicksight/user"
	principalassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ram/principalassociation"
	resourceassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ram/resourceassociation"
	resourceshare "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ram/resourceshare"
	resourceshareaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ram/resourceshareaccepter"
	clusterrds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/cluster"
	clusteractivitystream "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/clusteractivitystream"
	clusterendpointrds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/clusterendpoint"
	clusterinstancerds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/clusterinstance"
	clusterparametergrouprds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/clusterparametergroup"
	clusterroleassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/clusterroleassociation"
	clustersnapshotrds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/clustersnapshot"
	dbinstanceautomatedbackupsreplication "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/dbinstanceautomatedbackupsreplication"
	dbsnapshotcopy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/dbsnapshotcopy"
	eventsubscriptionrds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/eventsubscription"
	globalclusterrds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/globalcluster"
	instancerds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/instance"
	instanceroleassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/instanceroleassociation"
	instancestaterds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/instancestate"
	integrationrds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/integration"
	optiongroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/optiongroup"
	parametergrouprds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/parametergroup"
	proxy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/proxy"
	proxydefaulttargetgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/proxydefaulttargetgroup"
	proxyendpoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/proxyendpoint"
	proxytarget "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/proxytarget"
	snapshotrds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/snapshot"
	subnetgrouprds "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rds/subnetgroup"
	authenticationprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/authenticationprofile"
	clusterredshift "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/cluster"
	endpointaccess "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/endpointaccess"
	eventsubscriptionredshift "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/eventsubscription"
	hsmclientcertificate "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/hsmclientcertificate"
	hsmconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/hsmconfiguration"
	parametergroupredshift "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/parametergroup"
	resourcepolicyredshift "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/resourcepolicy"
	scheduledactionredshift "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/scheduledaction"
	snapshotcopygrant "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/snapshotcopygrant"
	snapshotschedule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/snapshotschedule"
	snapshotscheduleassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/snapshotscheduleassociation"
	subnetgroupredshift "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/subnetgroup"
	usagelimit "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshift/usagelimit"
	endpointaccessredshiftserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshiftserverless/endpointaccess"
	redshiftserverlessnamespace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshiftserverless/redshiftserverlessnamespace"
	resourcepolicyredshiftserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshiftserverless/resourcepolicy"
	snapshotredshiftserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshiftserverless/snapshot"
	usagelimitredshiftserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshiftserverless/usagelimit"
	workgroupredshiftserverless "github.com/upbound/provider-aws/v2/internal/controller/namespaced/redshiftserverless/workgroup"
	groupresourcegroups "github.com/upbound/provider-aws/v2/internal/controller/namespaced/resourcegroups/group"
	profile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rolesanywhere/profile"
	delegationset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/delegationset"
	healthcheck "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/healthcheck"
	hostedzonednssec "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/hostedzonednssec"
	querylog "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/querylog"
	record "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/record"
	resolverconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/resolverconfig"
	trafficpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/trafficpolicy"
	trafficpolicyinstance "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/trafficpolicyinstance"
	vpcassociationauthorization "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/vpcassociationauthorization"
	zone "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/zone"
	zoneassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53/zoneassociation"
	associationroute53profiles "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53profiles/association"
	profileroute53profiles "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53profiles/profile"
	resourceassociationroute53profiles "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53profiles/resourceassociation"
	clusterroute53recoverycontrolconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoverycontrolconfig/cluster"
	controlpanel "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoverycontrolconfig/controlpanel"
	routingcontrol "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoverycontrolconfig/routingcontrol"
	safetyrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoverycontrolconfig/safetyrule"
	cell "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoveryreadiness/cell"
	readinesscheck "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoveryreadiness/readinesscheck"
	recoverygroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoveryreadiness/recoverygroup"
	resourceset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53recoveryreadiness/resourceset"
	dnssecconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53resolver/dnssecconfig"
	endpointroute53resolver "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53resolver/endpoint"
	querylogconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53resolver/querylogconfig"
	querylogconfigassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53resolver/querylogconfigassociation"
	ruleroute53resolver "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53resolver/rule"
	ruleassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/route53resolver/ruleassociation"
	appmonitor "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rum/appmonitor"
	metricsdestination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/rum/metricsdestination"
	buckets3 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucket"
	bucketabac "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketabac"
	bucketaccelerateconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketaccelerateconfiguration"
	bucketacl "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketacl"
	bucketanalyticsconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketanalyticsconfiguration"
	bucketcorsconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketcorsconfiguration"
	bucketintelligenttieringconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketintelligenttieringconfiguration"
	bucketinventory "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketinventory"
	bucketlifecycleconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketlifecycleconfiguration"
	bucketlogging "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketlogging"
	bucketmetric "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketmetric"
	bucketnotification "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketnotification"
	bucketobject "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketobject"
	bucketobjectlockconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketobjectlockconfiguration"
	bucketownershipcontrols "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketownershipcontrols"
	bucketpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketpolicy"
	bucketpublicaccessblock "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketpublicaccessblock"
	bucketreplicationconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketreplicationconfiguration"
	bucketrequestpaymentconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketrequestpaymentconfiguration"
	bucketserversideencryptionconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketserversideencryptionconfiguration"
	bucketversioning "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketversioning"
	bucketwebsiteconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/bucketwebsiteconfiguration"
	directorybucket "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/directorybucket"
	object "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/object"
	objectcopy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3/objectcopy"
	accesspoints3control "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/accesspoint"
	accesspointpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/accesspointpolicy"
	accountpublicaccessblock "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/accountpublicaccessblock"
	multiregionaccesspoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/multiregionaccesspoint"
	multiregionaccesspointpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/multiregionaccesspointpolicy"
	objectlambdaaccesspoint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/objectlambdaaccesspoint"
	objectlambdaaccesspointpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/objectlambdaaccesspointpolicy"
	storagelensconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3control/storagelensconfiguration"
	accesspoints3files "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3files/accesspoint"
	filesystems3files "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3files/filesystem"
	filesystempolicys3files "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3files/filesystempolicy"
	mounttargets3files "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3files/mounttarget"
	synchronizationconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3files/synchronizationconfiguration"
	s3tablesnamespace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3tables/s3tablesnamespace"
	tables3tables "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3tables/table"
	tablebucket "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3tables/tablebucket"
	tablebucketpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3tables/tablebucketpolicy"
	tablebucketreplication "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3tables/tablebucketreplication"
	tablepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3tables/tablepolicy"
	tablereplication "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3tables/tablereplication"
	indexs3vectors "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3vectors/index"
	vectorbucket "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3vectors/vectorbucket"
	vectorbucketpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/s3vectors/vectorbucketpolicy"
	appsagemaker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/app"
	appimageconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/appimageconfig"
	coderepository "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/coderepository"
	devicesagemaker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/device"
	devicefleet "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/devicefleet"
	domainsagemaker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/domain"
	endpointsagemaker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/endpoint"
	endpointconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/endpointconfiguration"
	featuregroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/featuregroup"
	imagesagemaker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/image"
	imageversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/imageversion"
	mlflowtrackingserver "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/mlflowtrackingserver"
	modelsagemaker "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/model"
	modelpackagegroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/modelpackagegroup"
	modelpackagegrouppolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/modelpackagegrouppolicy"
	notebookinstance "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/notebookinstance"
	notebookinstancelifecycleconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/notebookinstancelifecycleconfiguration"
	servicecatalogportfoliostatus "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/servicecatalogportfoliostatus"
	space "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/space"
	studiolifecycleconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/studiolifecycleconfig"
	userprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/userprofile"
	workforce "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/workforce"
	workteam "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sagemaker/workteam"
	schedulescheduler "github.com/upbound/provider-aws/v2/internal/controller/namespaced/scheduler/schedule"
	schedulegroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/scheduler/schedulegroup"
	discoverer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/schemas/discoverer"
	registryschemas "github.com/upbound/provider-aws/v2/internal/controller/namespaced/schemas/registry"
	schemaschemas "github.com/upbound/provider-aws/v2/internal/controller/namespaced/schemas/schema"
	secret "github.com/upbound/provider-aws/v2/internal/controller/namespaced/secretsmanager/secret"
	secretpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/secretsmanager/secretpolicy"
	secretrotation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/secretsmanager/secretrotation"
	secretversion "github.com/upbound/provider-aws/v2/internal/controller/namespaced/secretsmanager/secretversion"
	accountsecurityhub "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/account"
	actiontarget "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/actiontarget"
	findingaggregator "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/findingaggregator"
	insight "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/insight"
	inviteaccepter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/inviteaccepter"
	membersecurityhub "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/member"
	productsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/productsubscription"
	standardssubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/securityhub/standardssubscription"
	cloudformationstack "github.com/upbound/provider-aws/v2/internal/controller/namespaced/serverlessrepo/cloudformationstack"
	budgetresourceassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/budgetresourceassociation"
	constraint "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/constraint"
	portfolio "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/portfolio"
	portfolioshare "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/portfolioshare"
	principalportfolioassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/principalportfolioassociation"
	product "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/product"
	productportfolioassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/productportfolioassociation"
	provisioningartifact "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/provisioningartifact"
	serviceaction "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/serviceaction"
	tagoption "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/tagoption"
	tagoptionresourceassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicecatalog/tagoptionresourceassociation"
	httpnamespace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicediscovery/httpnamespace"
	privatednsnamespace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicediscovery/privatednsnamespace"
	publicdnsnamespace "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicediscovery/publicdnsnamespace"
	serviceservicediscovery "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicediscovery/service"
	servicequota "github.com/upbound/provider-aws/v2/internal/controller/namespaced/servicequotas/servicequota"
	activereceiptruleset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/activereceiptruleset"
	configurationset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/configurationset"
	domaindkim "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/domaindkim"
	domainidentity "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/domainidentity"
	domainmailfrom "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/domainmailfrom"
	emailidentity "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/emailidentity"
	eventdestination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/eventdestination"
	identitynotificationtopic "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/identitynotificationtopic"
	identitypolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/identitypolicy"
	receiptfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/receiptfilter"
	receiptrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/receiptrule"
	receiptruleset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/receiptruleset"
	template "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ses/template"
	configurationsetsesv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/configurationset"
	configurationseteventdestination "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/configurationseteventdestination"
	dedicatedippool "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/dedicatedippool"
	emailidentitysesv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/emailidentity"
	emailidentityfeedbackattributes "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/emailidentityfeedbackattributes"
	emailidentitymailfromattributes "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/emailidentitymailfromattributes"
	tenant "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/tenant"
	tenantresourceassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sesv2/tenantresourceassociation"
	activity "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sfn/activity"
	statemachine "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sfn/statemachine"
	protection "github.com/upbound/provider-aws/v2/internal/controller/namespaced/shield/protection"
	protectionhealthcheckassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/shield/protectionhealthcheckassociation"
	signingjob "github.com/upbound/provider-aws/v2/internal/controller/namespaced/signer/signingjob"
	signingprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/signer/signingprofile"
	signingprofilepermission "github.com/upbound/provider-aws/v2/internal/controller/namespaced/signer/signingprofilepermission"
	platformapplication "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sns/platformapplication"
	smspreferences "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sns/smspreferences"
	topic "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sns/topic"
	topicpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sns/topicpolicy"
	topicsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sns/topicsubscription"
	queuesqs "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sqs/queue"
	queuepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sqs/queuepolicy"
	queueredriveallowpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sqs/queueredriveallowpolicy"
	queueredrivepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/sqs/queueredrivepolicy"
	activation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/activation"
	associationssm "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/association"
	defaultpatchbaseline "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/defaultpatchbaseline"
	document "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/document"
	maintenancewindow "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/maintenancewindow"
	maintenancewindowtarget "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/maintenancewindowtarget"
	maintenancewindowtask "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/maintenancewindowtask"
	parameter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/parameter"
	patchbaseline "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/patchbaseline"
	patchgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/patchgroup"
	resourcedatasync "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/resourcedatasync"
	servicesetting "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssm/servicesetting"
	accountassignment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssoadmin/accountassignment"
	customermanagedpolicyattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssoadmin/customermanagedpolicyattachment"
	instanceaccesscontrolattributes "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssoadmin/instanceaccesscontrolattributes"
	managedpolicyattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssoadmin/managedpolicyattachment"
	permissionsboundaryattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssoadmin/permissionsboundaryattachment"
	permissionset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssoadmin/permissionset"
	permissionsetinlinepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/ssoadmin/permissionsetinlinepolicy"
	domainswf "github.com/upbound/provider-aws/v2/internal/controller/namespaced/swf/domain"
	dbcluster "github.com/upbound/provider-aws/v2/internal/controller/namespaced/timestreaminfluxdb/dbcluster"
	dbinstance "github.com/upbound/provider-aws/v2/internal/controller/namespaced/timestreaminfluxdb/dbinstance"
	databasetimestreamwrite "github.com/upbound/provider-aws/v2/internal/controller/namespaced/timestreamwrite/database"
	tabletimestreamwrite "github.com/upbound/provider-aws/v2/internal/controller/namespaced/timestreamwrite/table"
	languagemodel "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transcribe/languagemodel"
	vocabularytranscribe "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transcribe/vocabulary"
	vocabularyfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transcribe/vocabularyfilter"
	connectortransfer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transfer/connector"
	server "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transfer/server"
	sshkey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transfer/sshkey"
	tagtransfer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transfer/tag"
	usertransfer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transfer/user"
	workflowtransfer "github.com/upbound/provider-aws/v2/internal/controller/namespaced/transfer/workflow"
	endpointverifiedaccess "github.com/upbound/provider-aws/v2/internal/controller/namespaced/verifiedaccess/endpoint"
	groupverifiedaccess "github.com/upbound/provider-aws/v2/internal/controller/namespaced/verifiedaccess/group"
	instanceverifiedaccess "github.com/upbound/provider-aws/v2/internal/controller/namespaced/verifiedaccess/instance"
	instanceloggingconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/verifiedaccess/instanceloggingconfiguration"
	instancetrustproviderattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/verifiedaccess/instancetrustproviderattachment"
	trustprovider "github.com/upbound/provider-aws/v2/internal/controller/namespaced/verifiedaccess/trustprovider"
	networkperformancemetricsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpc/networkperformancemetricsubscription"
	accesslogsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/accesslogsubscription"
	authpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/authpolicy"
	listenervpclattice "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/listener"
	listenerrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/listenerrule"
	resourceconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/resourceconfiguration"
	resourcegateway "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/resourcegateway"
	resourcepolicyvpclattice "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/resourcepolicy"
	servicevpclattice "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/service"
	servicenetwork "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/servicenetwork"
	servicenetworkresourceassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/servicenetworkresourceassociation"
	servicenetworkserviceassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/servicenetworkserviceassociation"
	servicenetworkvpcassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/servicenetworkvpcassociation"
	targetgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/targetgroup"
	targetgroupattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/vpclattice/targetgroupattachment"
	bytematchset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/bytematchset"
	geomatchset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/geomatchset"
	ipset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/ipset"
	ratebasedrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/ratebasedrule"
	regexmatchset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/regexmatchset"
	regexpatternset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/regexpatternset"
	rulewaf "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/rule"
	sizeconstraintset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/sizeconstraintset"
	sqlinjectionmatchset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/sqlinjectionmatchset"
	webacl "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/webacl"
	xssmatchset "github.com/upbound/provider-aws/v2/internal/controller/namespaced/waf/xssmatchset"
	bytematchsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/bytematchset"
	geomatchsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/geomatchset"
	ipsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/ipset"
	ratebasedrulewafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/ratebasedrule"
	regexmatchsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/regexmatchset"
	regexpatternsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/regexpatternset"
	rulewafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/rule"
	sizeconstraintsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/sizeconstraintset"
	sqlinjectionmatchsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/sqlinjectionmatchset"
	webaclwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/webacl"
	xssmatchsetwafregional "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafregional/xssmatchset"
	ipsetwafv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafv2/ipset"
	regexpatternsetwafv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafv2/regexpatternset"
	rulegroupwafv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafv2/rulegroup"
	webaclwafv2 "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafv2/webacl"
	webaclassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafv2/webaclassociation"
	webaclloggingconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafv2/webaclloggingconfiguration"
	webaclrulegroupassociation "github.com/upbound/provider-aws/v2/internal/controller/namespaced/wafv2/webaclrulegroupassociation"
	directoryworkspaces "github.com/upbound/provider-aws/v2/internal/controller/namespaced/workspaces/directory"
	ipgroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/workspaces/ipgroup"
	encryptionconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/xray/encryptionconfig"
	groupxray "github.com/upbound/provider-aws/v2/internal/controller/namespaced/xray/group"
	samplingrule "github.com/upbound/provider-aws/v2/internal/controller/namespaced/xray/samplingrule"
)

// Setup_monolith creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_monolith(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		analyzer.Setup,
		archiverule.Setup,
		alternatecontact.Setup,
		primarycontact.Setup,
		region.Setup,
		certificate.Setup,
		certificatevalidation.Setup,
		certificateacmpca.Setup,
		certificateauthority.Setup,
		certificateauthoritycertificate.Setup,
		permission.Setup,
		policy.Setup,
		registry.Setup,
		alertmanagerdefinition.Setup,
		rulegroupnamespace.Setup,
		scraper.Setup,
		workspace.Setup,
		app.Setup,
		backendenvironment.Setup,
		branch.Setup,
		webhook.Setup,
		account.Setup,
		apikey.Setup,
		authorizer.Setup,
		basepathmapping.Setup,
		clientcertificate.Setup,
		deployment.Setup,
		documentationpart.Setup,
		documentationversion.Setup,
		domainname.Setup,
		domainnameaccessassociation.Setup,
		gatewayresponse.Setup,
		integration.Setup,
		integrationresponse.Setup,
		method.Setup,
		methodresponse.Setup,
		methodsettings.Setup,
		model.Setup,
		requestvalidator.Setup,
		resource.Setup,
		restapi.Setup,
		restapipolicy.Setup,
		stage.Setup,
		usageplan.Setup,
		usageplankey.Setup,
		vpclink.Setup,
		api.Setup,
		apimapping.Setup,
		authorizerapigatewayv2.Setup,
		deploymentapigatewayv2.Setup,
		domainnameapigatewayv2.Setup,
		integrationapigatewayv2.Setup,
		integrationresponseapigatewayv2.Setup,
		modelapigatewayv2.Setup,
		route.Setup,
		routeresponse.Setup,
		routingrule.Setup,
		stageapigatewayv2.Setup,
		vpclinkapigatewayv2.Setup,
		policyappautoscaling.Setup,
		scheduledaction.Setup,
		target.Setup,
		application.Setup,
		configurationprofile.Setup,
		deploymentappconfig.Setup,
		deploymentstrategy.Setup,
		environment.Setup,
		extension.Setup,
		extensionassociation.Setup,
		hostedconfigurationversion.Setup,
		flow.Setup,
		eventintegration.Setup,
		applicationapplicationinsights.Setup,
		gatewayroute.Setup,
		mesh.Setup,
		routeappmesh.Setup,
		virtualgateway.Setup,
		virtualnode.Setup,
		virtualrouter.Setup,
		virtualservice.Setup,
		autoscalingconfigurationversion.Setup,
		connection.Setup,
		observabilityconfiguration.Setup,
		service.Setup,
		vpcconnector.Setup,
		directoryconfig.Setup,
		fleet.Setup,
		fleetstackassociation.Setup,
		imagebuilder.Setup,
		stack.Setup,
		user.Setup,
		userstackassociation.Setup,
		apicache.Setup,
		apikeyappsync.Setup,
		datasource.Setup,
		function.Setup,
		graphqlapi.Setup,
		resolver.Setup,
		database.Setup,
		datacatalog.Setup,
		namedquery.Setup,
		workgroup.Setup,
		attachment.Setup,
		autoscalinggroup.Setup,
		grouptag.Setup,
		launchconfiguration.Setup,
		lifecyclehook.Setup,
		notification.Setup,
		policyautoscaling.Setup,
		schedule.Setup,
		scalingplan.Setup,
		framework.Setup,
		globalsettings.Setup,
		logicallyairgappedvault.Setup,
		plan.Setup,
		regionsettings.Setup,
		reportplan.Setup,
		selection.Setup,
		vault.Setup,
		vaultlockconfiguration.Setup,
		vaultnotifications.Setup,
		vaultpolicy.Setup,
		computeenvironment.Setup,
		jobdefinition.Setup,
		jobqueue.Setup,
		schedulingpolicy.Setup,
		custommodel.Setup,
		evaluationjob.Setup,
		foundationmodelagreement.Setup,
		guardrail.Setup,
		guardrailversion.Setup,
		inferenceprofile.Setup,
		modelinvocationjob.Setup,
		modelinvocationloggingconfiguration.Setup,
		provisionedmodelthroughput.Setup,
		usecaseformodelaccess.Setup,
		agent.Setup,
		agentknowledgebaseassociation.Setup,
		datasourcebedrockagent.Setup,
		flowbedrockagent.Setup,
		knowledgebase.Setup,
		prompt.Setup,
		agentruntime.Setup,
		agentruntimeendpoint.Setup,
		apikeycredentialprovider.Setup,
		browser.Setup,
		browserprofile.Setup,
		codeinterpreter.Setup,
		evaluator.Setup,
		gateway.Setup,
		gatewayrule.Setup,
		gatewaytarget.Setup,
		harness.Setup,
		memory.Setup,
		memorystrategy.Setup,
		oauth2credentialprovider.Setup,
		onlineevaluationconfig.Setup,
		policybedrockagentcore.Setup,
		policyengine.Setup,
		resourcepolicy.Setup,
		tokenvaultcmk.Setup,
		workloadidentity.Setup,
		budget.Setup,
		budgetaction.Setup,
		anomalymonitor.Setup,
		voiceconnector.Setup,
		voiceconnectorgroup.Setup,
		voiceconnectorlogging.Setup,
		voiceconnectororigination.Setup,
		voiceconnectorstreaming.Setup,
		voiceconnectortermination.Setup,
		voiceconnectorterminationcredentials.Setup,
		environmentec2.Setup,
		environmentmembership.Setup,
		resourcecloudcontrol.Setup,
		stackcloudformation.Setup,
		stackset.Setup,
		stacksetinstance.Setup,
		anycastiplist.Setup,
		cachepolicy.Setup,
		distribution.Setup,
		fieldlevelencryptionconfig.Setup,
		fieldlevelencryptionprofile.Setup,
		functioncloudfront.Setup,
		keygroup.Setup,
		keyvaluestore.Setup,
		monitoringsubscription.Setup,
		originaccesscontrol.Setup,
		originaccessidentity.Setup,
		originrequestpolicy.Setup,
		publickey.Setup,
		realtimelogconfig.Setup,
		responseheaderspolicy.Setup,
		vpcorigin.Setup,
		domain.Setup,
		domainserviceaccesspolicy.Setup,
		eventdatastore.Setup,
		trail.Setup,
		compositealarm.Setup,
		dashboard.Setup,
		metricalarm.Setup,
		metricstream.Setup,
		apidestination.Setup,
		archive.Setup,
		bus.Setup,
		buspolicy.Setup,
		connectioncloudwatchevents.Setup,
		permissioncloudwatchevents.Setup,
		rule.Setup,
		targetcloudwatchevents.Setup,
		accountpolicy.Setup,
		definition.Setup,
		delivery.Setup,
		deliverydestination.Setup,
		deliverydestinationpolicy.Setup,
		deliverysource.Setup,
		destination.Setup,
		destinationpolicy.Setup,
		group.Setup,
		metricfilter.Setup,
		resourcepolicycloudwatchlogs.Setup,
		stream.Setup,
		subscriptionfilter.Setup,
		domaincodeartifact.Setup,
		domainpermissionspolicy.Setup,
		repository.Setup,
		repositorypermissionspolicy.Setup,
		project.Setup,
		reportgroup.Setup,
		sourcecredential.Setup,
		webhookcodebuild.Setup,
		approvalruletemplate.Setup,
		approvalruletemplateassociation.Setup,
		repositorycodecommit.Setup,
		trigger.Setup,
		profilinggroup.Setup,
		codepipeline.Setup,
		customactiontype.Setup,
		webhookcodepipeline.Setup,
		connectioncodestarconnections.Setup,
		host.Setup,
		notificationrule.Setup,
		cognitoidentitypoolproviderprincipaltag.Setup,
		pool.Setup,
		poolrolesattachment.Setup,
		identityprovider.Setup,
		logdeliveryconfiguration.Setup,
		resourceserver.Setup,
		riskconfiguration.Setup,
		usercognitoidp.Setup,
		usergroup.Setup,
		useringroup.Setup,
		userpool.Setup,
		userpoolclient.Setup,
		userpooldomain.Setup,
		userpooluicustomization.Setup,
		awsconfigurationrecorderstatus.Setup,
		configrule.Setup,
		configurationaggregator.Setup,
		configurationrecorder.Setup,
		conformancepack.Setup,
		deliverychannel.Setup,
		remediationconfiguration.Setup,
		botassociation.Setup,
		contactflow.Setup,
		contactflowmodule.Setup,
		hoursofoperation.Setup,
		instance.Setup,
		instancestorageconfig.Setup,
		lambdafunctionassociation.Setup,
		phonenumber.Setup,
		queue.Setup,
		quickconnect.Setup,
		routingprofile.Setup,
		securityprofile.Setup,
		userconnect.Setup,
		userhierarchystructure.Setup,
		vocabulary.Setup,
		reportdefinition.Setup,
		dataset.Setup,
		revision.Setup,
		pipeline.Setup,
		locations3.Setup,
		task.Setup,
		cluster.Setup,
		parametergroup.Setup,
		subnetgroup.Setup,
		appdeploy.Setup,
		deploymentconfig.Setup,
		deploymentgroup.Setup,
		graph.Setup,
		invitationaccepter.Setup,
		member.Setup,
		devicepool.Setup,
		instanceprofile.Setup,
		networkprofile.Setup,
		projectdevicefarm.Setup,
		testgridproject.Setup,
		upload.Setup,
		agentspace.Setup,
		asset.Setup,
		association.Setup,
		bgppeer.Setup,
		connectiondirectconnect.Setup,
		connectionassociation.Setup,
		gatewaydirectconnect.Setup,
		gatewayassociation.Setup,
		gatewayassociationproposal.Setup,
		hostedprivatevirtualinterface.Setup,
		hostedprivatevirtualinterfaceaccepter.Setup,
		hostedpublicvirtualinterface.Setup,
		hostedpublicvirtualinterfaceaccepter.Setup,
		hostedtransitvirtualinterface.Setup,
		hostedtransitvirtualinterfaceaccepter.Setup,
		lag.Setup,
		privatevirtualinterface.Setup,
		publicvirtualinterface.Setup,
		transitvirtualinterface.Setup,
		lifecyclepolicy.Setup,
		certificatedms.Setup,
		endpoint.Setup,
		eventsubscription.Setup,
		replicationinstance.Setup,
		replicationsubnetgroup.Setup,
		replicationtask.Setup,
		s3endpoint.Setup,
		clusterdocdb.Setup,
		clusterinstance.Setup,
		clusterparametergroup.Setup,
		clustersnapshot.Setup,
		eventsubscriptiondocdb.Setup,
		globalcluster.Setup,
		subnetgroupdocdb.Setup,
		conditionalforwarder.Setup,
		directory.Setup,
		shareddirectory.Setup,
		clusterdsql.Setup,
		clusterpeering.Setup,
		contributorinsights.Setup,
		globaltable.Setup,
		kinesisstreamingdestination.Setup,
		resourcepolicydynamodb.Setup,
		table.Setup,
		tableitem.Setup,
		tablereplica.Setup,
		tag.Setup,
		ami.Setup,
		amicopy.Setup,
		amilaunchpermission.Setup,
		availabilityzonegroup.Setup,
		capacityblockreservation.Setup,
		capacityreservation.Setup,
		carriergateway.Setup,
		customergateway.Setup,
		defaultnetworkacl.Setup,
		defaultroutetable.Setup,
		defaultsecuritygroup.Setup,
		defaultsubnet.Setup,
		defaultvpc.Setup,
		defaultvpcdhcpoptions.Setup,
		ebsdefaultkmskey.Setup,
		ebsencryptionbydefault.Setup,
		ebssnapshot.Setup,
		ebssnapshotcopy.Setup,
		ebssnapshotimport.Setup,
		ebsvolume.Setup,
		egressonlyinternetgateway.Setup,
		eip.Setup,
		eipassociation.Setup,
		fleetec2.Setup,
		flowlog.Setup,
		hostec2.Setup,
		instanceec2.Setup,
		instancestate.Setup,
		internetgateway.Setup,
		keypair.Setup,
		launchtemplate.Setup,
		mainroutetableassociation.Setup,
		managedprefixlist.Setup,
		managedprefixlistentry.Setup,
		natgateway.Setup,
		networkacl.Setup,
		networkaclrule.Setup,
		networkinsightsanalysis.Setup,
		networkinsightspath.Setup,
		networkinterface.Setup,
		networkinterfaceattachment.Setup,
		networkinterfacesgattachment.Setup,
		placementgroup.Setup,
		routeec2.Setup,
		routetable.Setup,
		routetableassociation.Setup,
		securitygroup.Setup,
		securitygroupegressrule.Setup,
		securitygroupingressrule.Setup,
		securitygrouprule.Setup,
		serialconsoleaccess.Setup,
		snapshotcreatevolumepermission.Setup,
		spotdatafeedsubscription.Setup,
		spotfleetrequest.Setup,
		spotinstancerequest.Setup,
		subnet.Setup,
		subnetcidrreservation.Setup,
		tagec2.Setup,
		trafficmirrorfilter.Setup,
		trafficmirrorfilterrule.Setup,
		transitgateway.Setup,
		transitgatewayconnect.Setup,
		transitgatewayconnectpeer.Setup,
		transitgatewaymulticastdomain.Setup,
		transitgatewaymulticastdomainassociation.Setup,
		transitgatewaymulticastgroupmember.Setup,
		transitgatewaymulticastgroupsource.Setup,
		transitgatewaypeeringattachment.Setup,
		transitgatewaypeeringattachmentaccepter.Setup,
		transitgatewaypolicytable.Setup,
		transitgatewayprefixlistreference.Setup,
		transitgatewayroute.Setup,
		transitgatewayroutetable.Setup,
		transitgatewayroutetableassociation.Setup,
		transitgatewayroutetablepropagation.Setup,
		transitgatewayvpcattachment.Setup,
		transitgatewayvpcattachmentaccepter.Setup,
		volumeattachment.Setup,
		vpc.Setup,
		vpcdhcpoptions.Setup,
		vpcdhcpoptionsassociation.Setup,
		vpcendpoint.Setup,
		vpcendpointconnectionaccepter.Setup,
		vpcendpointconnectionnotification.Setup,
		vpcendpointroutetableassociation.Setup,
		vpcendpointsecuritygroupassociation.Setup,
		vpcendpointservice.Setup,
		vpcendpointserviceallowedprincipal.Setup,
		vpcendpointsubnetassociation.Setup,
		vpcipam.Setup,
		vpcipampool.Setup,
		vpcipampoolcidr.Setup,
		vpcipampoolcidrallocation.Setup,
		vpcipamscope.Setup,
		vpcipv4cidrblockassociation.Setup,
		vpcipv6cidrblockassociation.Setup,
		vpcpeeringconnection.Setup,
		vpcpeeringconnectionaccepter.Setup,
		vpcpeeringconnectionoptions.Setup,
		vpnconnection.Setup,
		vpnconnectionroute.Setup,
		vpngateway.Setup,
		vpngatewayattachment.Setup,
		vpngatewayroutepropagation.Setup,
		lifecyclepolicyecr.Setup,
		pullthroughcacherule.Setup,
		registrypolicy.Setup,
		registryscanningconfiguration.Setup,
		replicationconfiguration.Setup,
		repositoryecr.Setup,
		repositorycreationtemplate.Setup,
		repositorypolicy.Setup,
		repositoryecrpublic.Setup,
		repositorypolicyecrpublic.Setup,
		accountsettingdefault.Setup,
		capacityprovider.Setup,
		clusterecs.Setup,
		clustercapacityproviders.Setup,
		serviceecs.Setup,
		taskdefinition.Setup,
		accesspoint.Setup,
		backuppolicy.Setup,
		filesystem.Setup,
		filesystempolicy.Setup,
		mounttarget.Setup,
		replicationconfigurationefs.Setup,
		accessentry.Setup,
		accesspolicyassociation.Setup,
		addon.Setup,
		capability.Setup,
		clustereks.Setup,
		clusterauth.Setup,
		fargateprofile.Setup,
		identityproviderconfig.Setup,
		nodegroup.Setup,
		podidentityassociation.Setup,
		clusterelasticache.Setup,
		globalreplicationgroup.Setup,
		parametergroupelasticache.Setup,
		replicationgroup.Setup,
		serverlesscache.Setup,
		subnetgroupelasticache.Setup,
		userelasticache.Setup,
		usergroupelasticache.Setup,
		applicationelasticbeanstalk.Setup,
		applicationversion.Setup,
		configurationtemplate.Setup,
		domainelasticsearch.Setup,
		domainpolicy.Setup,
		domainsamloptions.Setup,
		pipelineelastictranscoder.Setup,
		preset.Setup,
		appcookiestickinesspolicy.Setup,
		attachmentelb.Setup,
		backendserverpolicy.Setup,
		elb.Setup,
		lbcookiestickinesspolicy.Setup,
		lbsslnegotiationpolicy.Setup,
		listenerpolicy.Setup,
		policyelb.Setup,
		proxyprotocolpolicy.Setup,
		lb.Setup,
		lblistener.Setup,
		lblistenercertificate.Setup,
		lblistenerrule.Setup,
		lbtargetgroup.Setup,
		lbtargetgroupattachment.Setup,
		lbtruststore.Setup,
		securityconfiguration.Setup,
		virtualcluster.Setup,
		applicationemrserverless.Setup,
		feature.Setup,
		projectevidently.Setup,
		segment.Setup,
		deliverystream.Setup,
		experimenttemplate.Setup,
		backup.Setup,
		datarepositoryassociation.Setup,
		lustrefilesystem.Setup,
		ontapfilesystem.Setup,
		ontapstoragevirtualmachine.Setup,
		ontapvolume.Setup,
		windowsfilesystem.Setup,
		alias.Setup,
		build.Setup,
		fleetgamelift.Setup,
		gamesessionqueue.Setup,
		script.Setup,
		vaultglacier.Setup,
		vaultlock.Setup,
		accelerator.Setup,
		endpointgroup.Setup,
		listener.Setup,
		catalogdatabase.Setup,
		catalogtable.Setup,
		catalogtableoptimizer.Setup,
		classifier.Setup,
		connectionglue.Setup,
		crawler.Setup,
		datacatalogencryptionsettings.Setup,
		job.Setup,
		registryglue.Setup,
		resourcepolicyglue.Setup,
		schema.Setup,
		securityconfigurationglue.Setup,
		triggerglue.Setup,
		userdefinedfunction.Setup,
		workflow.Setup,
		licenseassociation.Setup,
		roleassociation.Setup,
		workspacegrafana.Setup,
		workspaceapikey.Setup,
		workspacesamlconfiguration.Setup,
		workspaceserviceaccount.Setup,
		workspaceserviceaccounttoken.Setup,
		detector.Setup,
		filter.Setup,
		malwareprotectionplan.Setup,
		memberguardduty.Setup,
		accesskey.Setup,
		accountalias.Setup,
		accountpasswordpolicy.Setup,
		groupiam.Setup,
		groupmembership.Setup,
		grouppolicyattachment.Setup,
		instanceprofileiam.Setup,
		openidconnectprovider.Setup,
		policyiam.Setup,
		role.Setup,
		rolepolicy.Setup,
		rolepolicyattachment.Setup,
		samlprovider.Setup,
		servercertificate.Setup,
		servicelinkedrole.Setup,
		servicespecificcredential.Setup,
		signingcertificate.Setup,
		useriam.Setup,
		usergroupmembership.Setup,
		userloginprofile.Setup,
		userpolicyattachment.Setup,
		usersshkey.Setup,
		virtualmfadevice.Setup,
		groupidentitystore.Setup,
		groupmembershipidentitystore.Setup,
		useridentitystore.Setup,
		component.Setup,
		containerrecipe.Setup,
		distributionconfiguration.Setup,
		image.Setup,
		imagepipeline.Setup,
		imagerecipe.Setup,
		infrastructureconfiguration.Setup,
		assessmenttarget.Setup,
		assessmenttemplate.Setup,
		resourcegroup.Setup,
		enabler.Setup,
		authorizeriot.Setup,
		certificateiot.Setup,
		domainconfiguration.Setup,
		indexingconfiguration.Setup,
		loggingoptions.Setup,
		policyiot.Setup,
		policyattachment.Setup,
		provisioningtemplate.Setup,
		rolealias.Setup,
		thing.Setup,
		thinggroup.Setup,
		thinggroupmembership.Setup,
		thingprincipalattachment.Setup,
		thingtype.Setup,
		topicrule.Setup,
		topicruledestination.Setup,
		channel.Setup,
		recordingconfiguration.Setup,
		clusterkafka.Setup,
		clusterpolicy.Setup,
		configuration.Setup,
		replicator.Setup,
		scramsecretassociation.Setup,
		serverlesscluster.Setup,
		singlescramsecretassociation.Setup,
		vpcconnection.Setup,
		connector.Setup,
		customplugin.Setup,
		workerconfiguration.Setup,
		datasourcekendra.Setup,
		experience.Setup,
		index.Setup,
		querysuggestionsblocklist.Setup,
		thesaurus.Setup,
		keyspace.Setup,
		tablekeyspaces.Setup,
		streamkinesis.Setup,
		streamconsumer.Setup,
		applicationkinesisanalytics.Setup,
		applicationkinesisanalyticsv2.Setup,
		applicationsnapshot.Setup,
		streamkinesisvideo.Setup,
		aliaskms.Setup,
		ciphertext.Setup,
		externalkey.Setup,
		grant.Setup,
		key.Setup,
		replicaexternalkey.Setup,
		replicakey.Setup,
		datacellsfilter.Setup,
		datalakesettings.Setup,
		identitycenterconfiguration.Setup,
		lftag.Setup,
		lftagexpression.Setup,
		optin.Setup,
		permissions.Setup,
		resourcelakeformation.Setup,
		resourcelftagattachment.Setup,
		resourcelftags.Setup,
		aliaslambda.Setup,
		codesigningconfig.Setup,
		eventsourcemapping.Setup,
		functionlambda.Setup,
		functioneventinvokeconfig.Setup,
		functionurl.Setup,
		invocation.Setup,
		layerversion.Setup,
		layerversionpermission.Setup,
		permissionlambda.Setup,
		provisionedconcurrencyconfig.Setup,
		runtimemanagementconfig.Setup,
		networkconnector.Setup,
		imagelambdamicrovms.Setup,
		microvm.Setup,
		bot.Setup,
		botalias.Setup,
		intent.Setup,
		slottype.Setup,
		associationlicensemanager.Setup,
		licenseconfiguration.Setup,
		bucket.Setup,
		certificatelightsail.Setup,
		containerservice.Setup,
		disk.Setup,
		diskattachment.Setup,
		domainlightsail.Setup,
		domainentry.Setup,
		instancelightsail.Setup,
		instancepublicports.Setup,
		keypairlightsail.Setup,
		lblightsail.Setup,
		lbattachment.Setup,
		lbcertificate.Setup,
		lbstickinesspolicy.Setup,
		staticip.Setup,
		staticipattachment.Setup,
		geofencecollection.Setup,
		placeindex.Setup,
		routecalculator.Setup,
		tracker.Setup,
		trackerassociation.Setup,
		accountmacie2.Setup,
		classificationjob.Setup,
		customdataidentifier.Setup,
		findingsfilter.Setup,
		invitationacceptermacie2.Setup,
		membermacie2.Setup,
		queuemediaconvert.Setup,
		channelmedialive.Setup,
		input.Setup,
		inputsecuritygroup.Setup,
		multiplex.Setup,
		channelmediapackage.Setup,
		container.Setup,
		containerpolicy.Setup,
		acl.Setup,
		clustermemorydb.Setup,
		multiregioncluster.Setup,
		parametergroupmemorydb.Setup,
		snapshot.Setup,
		subnetgroupmemorydb.Setup,
		usermemorydb.Setup,
		broker.Setup,
		configurationmq.Setup,
		usermq.Setup,
		environmentmwaa.Setup,
		clusterneptune.Setup,
		clusterendpoint.Setup,
		clusterinstanceneptune.Setup,
		clusterparametergroupneptune.Setup,
		clustersnapshotneptune.Setup,
		eventsubscriptionneptune.Setup,
		globalclusterneptune.Setup,
		parametergroupneptune.Setup,
		subnetgroupneptune.Setup,
		containerassociation.Setup,
		firewall.Setup,
		firewallpolicy.Setup,
		loggingconfiguration.Setup,
		rulegroup.Setup,
		attachmentaccepter.Setup,
		connectattachment.Setup,
		connectionnetworkmanager.Setup,
		corenetwork.Setup,
		customergatewayassociation.Setup,
		device.Setup,
		globalnetwork.Setup,
		link.Setup,
		linkassociation.Setup,
		site.Setup,
		transitgatewayconnectpeerassociation.Setup,
		transitgatewayregistration.Setup,
		vpcattachment.Setup,
		monitor.Setup,
		probe.Setup,
		linkoam.Setup,
		sink.Setup,
		sinkpolicy.Setup,
		authorizevpcendpointaccess.Setup,
		domainopensearch.Setup,
		domainpolicyopensearch.Setup,
		domainsamloptionsopensearch.Setup,
		vpcendpointopensearch.Setup,
		accesspolicy.Setup,
		collection.Setup,
		collectiongroup.Setup,
		lifecyclepolicyopensearchserverless.Setup,
		securityconfig.Setup,
		securitypolicy.Setup,
		vpcendpointopensearchserverless.Setup,
		accountorganizations.Setup,
		delegatedadministrator.Setup,
		organization.Setup,
		organizationalunit.Setup,
		policyorganizations.Setup,
		policyattachmentorganizations.Setup,
		pipelineosis.Setup,
		apppinpoint.Setup,
		smschannel.Setup,
		pipe.Setup,
		providerconfig.Setup,
		ledger.Setup,
		streamqldb.Setup,
		groupquicksight.Setup,
		userquicksight.Setup,
		principalassociation.Setup,
		resourceassociation.Setup,
		resourceshare.Setup,
		resourceshareaccepter.Setup,
		clusterrds.Setup,
		clusteractivitystream.Setup,
		clusterendpointrds.Setup,
		clusterinstancerds.Setup,
		clusterparametergrouprds.Setup,
		clusterroleassociation.Setup,
		clustersnapshotrds.Setup,
		dbinstanceautomatedbackupsreplication.Setup,
		dbsnapshotcopy.Setup,
		eventsubscriptionrds.Setup,
		globalclusterrds.Setup,
		instancerds.Setup,
		instanceroleassociation.Setup,
		instancestaterds.Setup,
		integrationrds.Setup,
		optiongroup.Setup,
		parametergrouprds.Setup,
		proxy.Setup,
		proxydefaulttargetgroup.Setup,
		proxyendpoint.Setup,
		proxytarget.Setup,
		snapshotrds.Setup,
		subnetgrouprds.Setup,
		authenticationprofile.Setup,
		clusterredshift.Setup,
		endpointaccess.Setup,
		eventsubscriptionredshift.Setup,
		hsmclientcertificate.Setup,
		hsmconfiguration.Setup,
		parametergroupredshift.Setup,
		resourcepolicyredshift.Setup,
		scheduledactionredshift.Setup,
		snapshotcopygrant.Setup,
		snapshotschedule.Setup,
		snapshotscheduleassociation.Setup,
		subnetgroupredshift.Setup,
		usagelimit.Setup,
		endpointaccessredshiftserverless.Setup,
		redshiftserverlessnamespace.Setup,
		resourcepolicyredshiftserverless.Setup,
		snapshotredshiftserverless.Setup,
		usagelimitredshiftserverless.Setup,
		workgroupredshiftserverless.Setup,
		groupresourcegroups.Setup,
		profile.Setup,
		delegationset.Setup,
		healthcheck.Setup,
		hostedzonednssec.Setup,
		querylog.Setup,
		record.Setup,
		resolverconfig.Setup,
		trafficpolicy.Setup,
		trafficpolicyinstance.Setup,
		vpcassociationauthorization.Setup,
		zone.Setup,
		zoneassociation.Setup,
		associationroute53profiles.Setup,
		profileroute53profiles.Setup,
		resourceassociationroute53profiles.Setup,
		clusterroute53recoverycontrolconfig.Setup,
		controlpanel.Setup,
		routingcontrol.Setup,
		safetyrule.Setup,
		cell.Setup,
		readinesscheck.Setup,
		recoverygroup.Setup,
		resourceset.Setup,
		dnssecconfig.Setup,
		endpointroute53resolver.Setup,
		querylogconfig.Setup,
		querylogconfigassociation.Setup,
		ruleroute53resolver.Setup,
		ruleassociation.Setup,
		appmonitor.Setup,
		metricsdestination.Setup,
		buckets3.Setup,
		bucketabac.Setup,
		bucketaccelerateconfiguration.Setup,
		bucketacl.Setup,
		bucketanalyticsconfiguration.Setup,
		bucketcorsconfiguration.Setup,
		bucketintelligenttieringconfiguration.Setup,
		bucketinventory.Setup,
		bucketlifecycleconfiguration.Setup,
		bucketlogging.Setup,
		bucketmetric.Setup,
		bucketnotification.Setup,
		bucketobject.Setup,
		bucketobjectlockconfiguration.Setup,
		bucketownershipcontrols.Setup,
		bucketpolicy.Setup,
		bucketpublicaccessblock.Setup,
		bucketreplicationconfiguration.Setup,
		bucketrequestpaymentconfiguration.Setup,
		bucketserversideencryptionconfiguration.Setup,
		bucketversioning.Setup,
		bucketwebsiteconfiguration.Setup,
		directorybucket.Setup,
		object.Setup,
		objectcopy.Setup,
		accesspoints3control.Setup,
		accesspointpolicy.Setup,
		accountpublicaccessblock.Setup,
		multiregionaccesspoint.Setup,
		multiregionaccesspointpolicy.Setup,
		objectlambdaaccesspoint.Setup,
		objectlambdaaccesspointpolicy.Setup,
		storagelensconfiguration.Setup,
		accesspoints3files.Setup,
		filesystems3files.Setup,
		filesystempolicys3files.Setup,
		mounttargets3files.Setup,
		synchronizationconfiguration.Setup,
		s3tablesnamespace.Setup,
		tables3tables.Setup,
		tablebucket.Setup,
		tablebucketpolicy.Setup,
		tablebucketreplication.Setup,
		tablepolicy.Setup,
		tablereplication.Setup,
		indexs3vectors.Setup,
		vectorbucket.Setup,
		vectorbucketpolicy.Setup,
		appsagemaker.Setup,
		appimageconfig.Setup,
		coderepository.Setup,
		devicesagemaker.Setup,
		devicefleet.Setup,
		domainsagemaker.Setup,
		endpointsagemaker.Setup,
		endpointconfiguration.Setup,
		featuregroup.Setup,
		imagesagemaker.Setup,
		imageversion.Setup,
		mlflowtrackingserver.Setup,
		modelsagemaker.Setup,
		modelpackagegroup.Setup,
		modelpackagegrouppolicy.Setup,
		notebookinstance.Setup,
		notebookinstancelifecycleconfiguration.Setup,
		servicecatalogportfoliostatus.Setup,
		space.Setup,
		studiolifecycleconfig.Setup,
		userprofile.Setup,
		workforce.Setup,
		workteam.Setup,
		schedulescheduler.Setup,
		schedulegroup.Setup,
		discoverer.Setup,
		registryschemas.Setup,
		schemaschemas.Setup,
		secret.Setup,
		secretpolicy.Setup,
		secretrotation.Setup,
		secretversion.Setup,
		accountsecurityhub.Setup,
		actiontarget.Setup,
		findingaggregator.Setup,
		insight.Setup,
		inviteaccepter.Setup,
		membersecurityhub.Setup,
		productsubscription.Setup,
		standardssubscription.Setup,
		cloudformationstack.Setup,
		budgetresourceassociation.Setup,
		constraint.Setup,
		portfolio.Setup,
		portfolioshare.Setup,
		principalportfolioassociation.Setup,
		product.Setup,
		productportfolioassociation.Setup,
		provisioningartifact.Setup,
		serviceaction.Setup,
		tagoption.Setup,
		tagoptionresourceassociation.Setup,
		httpnamespace.Setup,
		privatednsnamespace.Setup,
		publicdnsnamespace.Setup,
		serviceservicediscovery.Setup,
		servicequota.Setup,
		activereceiptruleset.Setup,
		configurationset.Setup,
		domaindkim.Setup,
		domainidentity.Setup,
		domainmailfrom.Setup,
		emailidentity.Setup,
		eventdestination.Setup,
		identitynotificationtopic.Setup,
		identitypolicy.Setup,
		receiptfilter.Setup,
		receiptrule.Setup,
		receiptruleset.Setup,
		template.Setup,
		configurationsetsesv2.Setup,
		configurationseteventdestination.Setup,
		dedicatedippool.Setup,
		emailidentitysesv2.Setup,
		emailidentityfeedbackattributes.Setup,
		emailidentitymailfromattributes.Setup,
		tenant.Setup,
		tenantresourceassociation.Setup,
		activity.Setup,
		statemachine.Setup,
		protection.Setup,
		protectionhealthcheckassociation.Setup,
		signingjob.Setup,
		signingprofile.Setup,
		signingprofilepermission.Setup,
		platformapplication.Setup,
		smspreferences.Setup,
		topic.Setup,
		topicpolicy.Setup,
		topicsubscription.Setup,
		queuesqs.Setup,
		queuepolicy.Setup,
		queueredriveallowpolicy.Setup,
		queueredrivepolicy.Setup,
		activation.Setup,
		associationssm.Setup,
		defaultpatchbaseline.Setup,
		document.Setup,
		maintenancewindow.Setup,
		maintenancewindowtarget.Setup,
		maintenancewindowtask.Setup,
		parameter.Setup,
		patchbaseline.Setup,
		patchgroup.Setup,
		resourcedatasync.Setup,
		servicesetting.Setup,
		accountassignment.Setup,
		customermanagedpolicyattachment.Setup,
		instanceaccesscontrolattributes.Setup,
		managedpolicyattachment.Setup,
		permissionsboundaryattachment.Setup,
		permissionset.Setup,
		permissionsetinlinepolicy.Setup,
		domainswf.Setup,
		dbcluster.Setup,
		dbinstance.Setup,
		databasetimestreamwrite.Setup,
		tabletimestreamwrite.Setup,
		languagemodel.Setup,
		vocabularytranscribe.Setup,
		vocabularyfilter.Setup,
		connectortransfer.Setup,
		server.Setup,
		sshkey.Setup,
		tagtransfer.Setup,
		usertransfer.Setup,
		workflowtransfer.Setup,
		endpointverifiedaccess.Setup,
		groupverifiedaccess.Setup,
		instanceverifiedaccess.Setup,
		instanceloggingconfiguration.Setup,
		instancetrustproviderattachment.Setup,
		trustprovider.Setup,
		networkperformancemetricsubscription.Setup,
		accesslogsubscription.Setup,
		authpolicy.Setup,
		listenervpclattice.Setup,
		listenerrule.Setup,
		resourceconfiguration.Setup,
		resourcegateway.Setup,
		resourcepolicyvpclattice.Setup,
		servicevpclattice.Setup,
		servicenetwork.Setup,
		servicenetworkresourceassociation.Setup,
		servicenetworkserviceassociation.Setup,
		servicenetworkvpcassociation.Setup,
		targetgroup.Setup,
		targetgroupattachment.Setup,
		bytematchset.Setup,
		geomatchset.Setup,
		ipset.Setup,
		ratebasedrule.Setup,
		regexmatchset.Setup,
		regexpatternset.Setup,
		rulewaf.Setup,
		sizeconstraintset.Setup,
		sqlinjectionmatchset.Setup,
		webacl.Setup,
		xssmatchset.Setup,
		bytematchsetwafregional.Setup,
		geomatchsetwafregional.Setup,
		ipsetwafregional.Setup,
		ratebasedrulewafregional.Setup,
		regexmatchsetwafregional.Setup,
		regexpatternsetwafregional.Setup,
		rulewafregional.Setup,
		sizeconstraintsetwafregional.Setup,
		sqlinjectionmatchsetwafregional.Setup,
		webaclwafregional.Setup,
		xssmatchsetwafregional.Setup,
		ipsetwafv2.Setup,
		regexpatternsetwafv2.Setup,
		rulegroupwafv2.Setup,
		webaclwafv2.Setup,
		webaclassociation.Setup,
		webaclloggingconfiguration.Setup,
		webaclrulegroupassociation.Setup,
		directoryworkspaces.Setup,
		ipgroup.Setup,
		encryptionconfig.Setup,
		groupxray.Setup,
		samplingrule.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_monolith creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_monolith(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		analyzer.SetupGated,
		archiverule.SetupGated,
		alternatecontact.SetupGated,
		primarycontact.SetupGated,
		region.SetupGated,
		certificate.SetupGated,
		certificatevalidation.SetupGated,
		certificateacmpca.SetupGated,
		certificateauthority.SetupGated,
		certificateauthoritycertificate.SetupGated,
		permission.SetupGated,
		policy.SetupGated,
		registry.SetupGated,
		alertmanagerdefinition.SetupGated,
		rulegroupnamespace.SetupGated,
		scraper.SetupGated,
		workspace.SetupGated,
		app.SetupGated,
		backendenvironment.SetupGated,
		branch.SetupGated,
		webhook.SetupGated,
		account.SetupGated,
		apikey.SetupGated,
		authorizer.SetupGated,
		basepathmapping.SetupGated,
		clientcertificate.SetupGated,
		deployment.SetupGated,
		documentationpart.SetupGated,
		documentationversion.SetupGated,
		domainname.SetupGated,
		domainnameaccessassociation.SetupGated,
		gatewayresponse.SetupGated,
		integration.SetupGated,
		integrationresponse.SetupGated,
		method.SetupGated,
		methodresponse.SetupGated,
		methodsettings.SetupGated,
		model.SetupGated,
		requestvalidator.SetupGated,
		resource.SetupGated,
		restapi.SetupGated,
		restapipolicy.SetupGated,
		stage.SetupGated,
		usageplan.SetupGated,
		usageplankey.SetupGated,
		vpclink.SetupGated,
		api.SetupGated,
		apimapping.SetupGated,
		authorizerapigatewayv2.SetupGated,
		deploymentapigatewayv2.SetupGated,
		domainnameapigatewayv2.SetupGated,
		integrationapigatewayv2.SetupGated,
		integrationresponseapigatewayv2.SetupGated,
		modelapigatewayv2.SetupGated,
		route.SetupGated,
		routeresponse.SetupGated,
		routingrule.SetupGated,
		stageapigatewayv2.SetupGated,
		vpclinkapigatewayv2.SetupGated,
		policyappautoscaling.SetupGated,
		scheduledaction.SetupGated,
		target.SetupGated,
		application.SetupGated,
		configurationprofile.SetupGated,
		deploymentappconfig.SetupGated,
		deploymentstrategy.SetupGated,
		environment.SetupGated,
		extension.SetupGated,
		extensionassociation.SetupGated,
		hostedconfigurationversion.SetupGated,
		flow.SetupGated,
		eventintegration.SetupGated,
		applicationapplicationinsights.SetupGated,
		gatewayroute.SetupGated,
		mesh.SetupGated,
		routeappmesh.SetupGated,
		virtualgateway.SetupGated,
		virtualnode.SetupGated,
		virtualrouter.SetupGated,
		virtualservice.SetupGated,
		autoscalingconfigurationversion.SetupGated,
		connection.SetupGated,
		observabilityconfiguration.SetupGated,
		service.SetupGated,
		vpcconnector.SetupGated,
		directoryconfig.SetupGated,
		fleet.SetupGated,
		fleetstackassociation.SetupGated,
		imagebuilder.SetupGated,
		stack.SetupGated,
		user.SetupGated,
		userstackassociation.SetupGated,
		apicache.SetupGated,
		apikeyappsync.SetupGated,
		datasource.SetupGated,
		function.SetupGated,
		graphqlapi.SetupGated,
		resolver.SetupGated,
		database.SetupGated,
		datacatalog.SetupGated,
		namedquery.SetupGated,
		workgroup.SetupGated,
		attachment.SetupGated,
		autoscalinggroup.SetupGated,
		grouptag.SetupGated,
		launchconfiguration.SetupGated,
		lifecyclehook.SetupGated,
		notification.SetupGated,
		policyautoscaling.SetupGated,
		schedule.SetupGated,
		scalingplan.SetupGated,
		framework.SetupGated,
		globalsettings.SetupGated,
		logicallyairgappedvault.SetupGated,
		plan.SetupGated,
		regionsettings.SetupGated,
		reportplan.SetupGated,
		selection.SetupGated,
		vault.SetupGated,
		vaultlockconfiguration.SetupGated,
		vaultnotifications.SetupGated,
		vaultpolicy.SetupGated,
		computeenvironment.SetupGated,
		jobdefinition.SetupGated,
		jobqueue.SetupGated,
		schedulingpolicy.SetupGated,
		custommodel.SetupGated,
		evaluationjob.SetupGated,
		foundationmodelagreement.SetupGated,
		guardrail.SetupGated,
		guardrailversion.SetupGated,
		inferenceprofile.SetupGated,
		modelinvocationjob.SetupGated,
		modelinvocationloggingconfiguration.SetupGated,
		provisionedmodelthroughput.SetupGated,
		usecaseformodelaccess.SetupGated,
		agent.SetupGated,
		agentknowledgebaseassociation.SetupGated,
		datasourcebedrockagent.SetupGated,
		flowbedrockagent.SetupGated,
		knowledgebase.SetupGated,
		prompt.SetupGated,
		agentruntime.SetupGated,
		agentruntimeendpoint.SetupGated,
		apikeycredentialprovider.SetupGated,
		browser.SetupGated,
		browserprofile.SetupGated,
		codeinterpreter.SetupGated,
		evaluator.SetupGated,
		gateway.SetupGated,
		gatewayrule.SetupGated,
		gatewaytarget.SetupGated,
		harness.SetupGated,
		memory.SetupGated,
		memorystrategy.SetupGated,
		oauth2credentialprovider.SetupGated,
		onlineevaluationconfig.SetupGated,
		policybedrockagentcore.SetupGated,
		policyengine.SetupGated,
		resourcepolicy.SetupGated,
		tokenvaultcmk.SetupGated,
		workloadidentity.SetupGated,
		budget.SetupGated,
		budgetaction.SetupGated,
		anomalymonitor.SetupGated,
		voiceconnector.SetupGated,
		voiceconnectorgroup.SetupGated,
		voiceconnectorlogging.SetupGated,
		voiceconnectororigination.SetupGated,
		voiceconnectorstreaming.SetupGated,
		voiceconnectortermination.SetupGated,
		voiceconnectorterminationcredentials.SetupGated,
		environmentec2.SetupGated,
		environmentmembership.SetupGated,
		resourcecloudcontrol.SetupGated,
		stackcloudformation.SetupGated,
		stackset.SetupGated,
		stacksetinstance.SetupGated,
		anycastiplist.SetupGated,
		cachepolicy.SetupGated,
		distribution.SetupGated,
		fieldlevelencryptionconfig.SetupGated,
		fieldlevelencryptionprofile.SetupGated,
		functioncloudfront.SetupGated,
		keygroup.SetupGated,
		keyvaluestore.SetupGated,
		monitoringsubscription.SetupGated,
		originaccesscontrol.SetupGated,
		originaccessidentity.SetupGated,
		originrequestpolicy.SetupGated,
		publickey.SetupGated,
		realtimelogconfig.SetupGated,
		responseheaderspolicy.SetupGated,
		vpcorigin.SetupGated,
		domain.SetupGated,
		domainserviceaccesspolicy.SetupGated,
		eventdatastore.SetupGated,
		trail.SetupGated,
		compositealarm.SetupGated,
		dashboard.SetupGated,
		metricalarm.SetupGated,
		metricstream.SetupGated,
		apidestination.SetupGated,
		archive.SetupGated,
		bus.SetupGated,
		buspolicy.SetupGated,
		connectioncloudwatchevents.SetupGated,
		permissioncloudwatchevents.SetupGated,
		rule.SetupGated,
		targetcloudwatchevents.SetupGated,
		accountpolicy.SetupGated,
		definition.SetupGated,
		delivery.SetupGated,
		deliverydestination.SetupGated,
		deliverydestinationpolicy.SetupGated,
		deliverysource.SetupGated,
		destination.SetupGated,
		destinationpolicy.SetupGated,
		group.SetupGated,
		metricfilter.SetupGated,
		resourcepolicycloudwatchlogs.SetupGated,
		stream.SetupGated,
		subscriptionfilter.SetupGated,
		domaincodeartifact.SetupGated,
		domainpermissionspolicy.SetupGated,
		repository.SetupGated,
		repositorypermissionspolicy.SetupGated,
		project.SetupGated,
		reportgroup.SetupGated,
		sourcecredential.SetupGated,
		webhookcodebuild.SetupGated,
		approvalruletemplate.SetupGated,
		approvalruletemplateassociation.SetupGated,
		repositorycodecommit.SetupGated,
		trigger.SetupGated,
		profilinggroup.SetupGated,
		codepipeline.SetupGated,
		customactiontype.SetupGated,
		webhookcodepipeline.SetupGated,
		connectioncodestarconnections.SetupGated,
		host.SetupGated,
		notificationrule.SetupGated,
		cognitoidentitypoolproviderprincipaltag.SetupGated,
		pool.SetupGated,
		poolrolesattachment.SetupGated,
		identityprovider.SetupGated,
		logdeliveryconfiguration.SetupGated,
		resourceserver.SetupGated,
		riskconfiguration.SetupGated,
		usercognitoidp.SetupGated,
		usergroup.SetupGated,
		useringroup.SetupGated,
		userpool.SetupGated,
		userpoolclient.SetupGated,
		userpooldomain.SetupGated,
		userpooluicustomization.SetupGated,
		awsconfigurationrecorderstatus.SetupGated,
		configrule.SetupGated,
		configurationaggregator.SetupGated,
		configurationrecorder.SetupGated,
		conformancepack.SetupGated,
		deliverychannel.SetupGated,
		remediationconfiguration.SetupGated,
		botassociation.SetupGated,
		contactflow.SetupGated,
		contactflowmodule.SetupGated,
		hoursofoperation.SetupGated,
		instance.SetupGated,
		instancestorageconfig.SetupGated,
		lambdafunctionassociation.SetupGated,
		phonenumber.SetupGated,
		queue.SetupGated,
		quickconnect.SetupGated,
		routingprofile.SetupGated,
		securityprofile.SetupGated,
		userconnect.SetupGated,
		userhierarchystructure.SetupGated,
		vocabulary.SetupGated,
		reportdefinition.SetupGated,
		dataset.SetupGated,
		revision.SetupGated,
		pipeline.SetupGated,
		locations3.SetupGated,
		task.SetupGated,
		cluster.SetupGated,
		parametergroup.SetupGated,
		subnetgroup.SetupGated,
		appdeploy.SetupGated,
		deploymentconfig.SetupGated,
		deploymentgroup.SetupGated,
		graph.SetupGated,
		invitationaccepter.SetupGated,
		member.SetupGated,
		devicepool.SetupGated,
		instanceprofile.SetupGated,
		networkprofile.SetupGated,
		projectdevicefarm.SetupGated,
		testgridproject.SetupGated,
		upload.SetupGated,
		agentspace.SetupGated,
		asset.SetupGated,
		association.SetupGated,
		bgppeer.SetupGated,
		connectiondirectconnect.SetupGated,
		connectionassociation.SetupGated,
		gatewaydirectconnect.SetupGated,
		gatewayassociation.SetupGated,
		gatewayassociationproposal.SetupGated,
		hostedprivatevirtualinterface.SetupGated,
		hostedprivatevirtualinterfaceaccepter.SetupGated,
		hostedpublicvirtualinterface.SetupGated,
		hostedpublicvirtualinterfaceaccepter.SetupGated,
		hostedtransitvirtualinterface.SetupGated,
		hostedtransitvirtualinterfaceaccepter.SetupGated,
		lag.SetupGated,
		privatevirtualinterface.SetupGated,
		publicvirtualinterface.SetupGated,
		transitvirtualinterface.SetupGated,
		lifecyclepolicy.SetupGated,
		certificatedms.SetupGated,
		endpoint.SetupGated,
		eventsubscription.SetupGated,
		replicationinstance.SetupGated,
		replicationsubnetgroup.SetupGated,
		replicationtask.SetupGated,
		s3endpoint.SetupGated,
		clusterdocdb.SetupGated,
		clusterinstance.SetupGated,
		clusterparametergroup.SetupGated,
		clustersnapshot.SetupGated,
		eventsubscriptiondocdb.SetupGated,
		globalcluster.SetupGated,
		subnetgroupdocdb.SetupGated,
		conditionalforwarder.SetupGated,
		directory.SetupGated,
		shareddirectory.SetupGated,
		clusterdsql.SetupGated,
		clusterpeering.SetupGated,
		contributorinsights.SetupGated,
		globaltable.SetupGated,
		kinesisstreamingdestination.SetupGated,
		resourcepolicydynamodb.SetupGated,
		table.SetupGated,
		tableitem.SetupGated,
		tablereplica.SetupGated,
		tag.SetupGated,
		ami.SetupGated,
		amicopy.SetupGated,
		amilaunchpermission.SetupGated,
		availabilityzonegroup.SetupGated,
		capacityblockreservation.SetupGated,
		capacityreservation.SetupGated,
		carriergateway.SetupGated,
		customergateway.SetupGated,
		defaultnetworkacl.SetupGated,
		defaultroutetable.SetupGated,
		defaultsecuritygroup.SetupGated,
		defaultsubnet.SetupGated,
		defaultvpc.SetupGated,
		defaultvpcdhcpoptions.SetupGated,
		ebsdefaultkmskey.SetupGated,
		ebsencryptionbydefault.SetupGated,
		ebssnapshot.SetupGated,
		ebssnapshotcopy.SetupGated,
		ebssnapshotimport.SetupGated,
		ebsvolume.SetupGated,
		egressonlyinternetgateway.SetupGated,
		eip.SetupGated,
		eipassociation.SetupGated,
		fleetec2.SetupGated,
		flowlog.SetupGated,
		hostec2.SetupGated,
		instanceec2.SetupGated,
		instancestate.SetupGated,
		internetgateway.SetupGated,
		keypair.SetupGated,
		launchtemplate.SetupGated,
		mainroutetableassociation.SetupGated,
		managedprefixlist.SetupGated,
		managedprefixlistentry.SetupGated,
		natgateway.SetupGated,
		networkacl.SetupGated,
		networkaclrule.SetupGated,
		networkinsightsanalysis.SetupGated,
		networkinsightspath.SetupGated,
		networkinterface.SetupGated,
		networkinterfaceattachment.SetupGated,
		networkinterfacesgattachment.SetupGated,
		placementgroup.SetupGated,
		routeec2.SetupGated,
		routetable.SetupGated,
		routetableassociation.SetupGated,
		securitygroup.SetupGated,
		securitygroupegressrule.SetupGated,
		securitygroupingressrule.SetupGated,
		securitygrouprule.SetupGated,
		serialconsoleaccess.SetupGated,
		snapshotcreatevolumepermission.SetupGated,
		spotdatafeedsubscription.SetupGated,
		spotfleetrequest.SetupGated,
		spotinstancerequest.SetupGated,
		subnet.SetupGated,
		subnetcidrreservation.SetupGated,
		tagec2.SetupGated,
		trafficmirrorfilter.SetupGated,
		trafficmirrorfilterrule.SetupGated,
		transitgateway.SetupGated,
		transitgatewayconnect.SetupGated,
		transitgatewayconnectpeer.SetupGated,
		transitgatewaymulticastdomain.SetupGated,
		transitgatewaymulticastdomainassociation.SetupGated,
		transitgatewaymulticastgroupmember.SetupGated,
		transitgatewaymulticastgroupsource.SetupGated,
		transitgatewaypeeringattachment.SetupGated,
		transitgatewaypeeringattachmentaccepter.SetupGated,
		transitgatewaypolicytable.SetupGated,
		transitgatewayprefixlistreference.SetupGated,
		transitgatewayroute.SetupGated,
		transitgatewayroutetable.SetupGated,
		transitgatewayroutetableassociation.SetupGated,
		transitgatewayroutetablepropagation.SetupGated,
		transitgatewayvpcattachment.SetupGated,
		transitgatewayvpcattachmentaccepter.SetupGated,
		volumeattachment.SetupGated,
		vpc.SetupGated,
		vpcdhcpoptions.SetupGated,
		vpcdhcpoptionsassociation.SetupGated,
		vpcendpoint.SetupGated,
		vpcendpointconnectionaccepter.SetupGated,
		vpcendpointconnectionnotification.SetupGated,
		vpcendpointroutetableassociation.SetupGated,
		vpcendpointsecuritygroupassociation.SetupGated,
		vpcendpointservice.SetupGated,
		vpcendpointserviceallowedprincipal.SetupGated,
		vpcendpointsubnetassociation.SetupGated,
		vpcipam.SetupGated,
		vpcipampool.SetupGated,
		vpcipampoolcidr.SetupGated,
		vpcipampoolcidrallocation.SetupGated,
		vpcipamscope.SetupGated,
		vpcipv4cidrblockassociation.SetupGated,
		vpcipv6cidrblockassociation.SetupGated,
		vpcpeeringconnection.SetupGated,
		vpcpeeringconnectionaccepter.SetupGated,
		vpcpeeringconnectionoptions.SetupGated,
		vpnconnection.SetupGated,
		vpnconnectionroute.SetupGated,
		vpngateway.SetupGated,
		vpngatewayattachment.SetupGated,
		vpngatewayroutepropagation.SetupGated,
		lifecyclepolicyecr.SetupGated,
		pullthroughcacherule.SetupGated,
		registrypolicy.SetupGated,
		registryscanningconfiguration.SetupGated,
		replicationconfiguration.SetupGated,
		repositoryecr.SetupGated,
		repositorycreationtemplate.SetupGated,
		repositorypolicy.SetupGated,
		repositoryecrpublic.SetupGated,
		repositorypolicyecrpublic.SetupGated,
		accountsettingdefault.SetupGated,
		capacityprovider.SetupGated,
		clusterecs.SetupGated,
		clustercapacityproviders.SetupGated,
		serviceecs.SetupGated,
		taskdefinition.SetupGated,
		accesspoint.SetupGated,
		backuppolicy.SetupGated,
		filesystem.SetupGated,
		filesystempolicy.SetupGated,
		mounttarget.SetupGated,
		replicationconfigurationefs.SetupGated,
		accessentry.SetupGated,
		accesspolicyassociation.SetupGated,
		addon.SetupGated,
		capability.SetupGated,
		clustereks.SetupGated,
		clusterauth.SetupGated,
		fargateprofile.SetupGated,
		identityproviderconfig.SetupGated,
		nodegroup.SetupGated,
		podidentityassociation.SetupGated,
		clusterelasticache.SetupGated,
		globalreplicationgroup.SetupGated,
		parametergroupelasticache.SetupGated,
		replicationgroup.SetupGated,
		serverlesscache.SetupGated,
		subnetgroupelasticache.SetupGated,
		userelasticache.SetupGated,
		usergroupelasticache.SetupGated,
		applicationelasticbeanstalk.SetupGated,
		applicationversion.SetupGated,
		configurationtemplate.SetupGated,
		domainelasticsearch.SetupGated,
		domainpolicy.SetupGated,
		domainsamloptions.SetupGated,
		pipelineelastictranscoder.SetupGated,
		preset.SetupGated,
		appcookiestickinesspolicy.SetupGated,
		attachmentelb.SetupGated,
		backendserverpolicy.SetupGated,
		elb.SetupGated,
		lbcookiestickinesspolicy.SetupGated,
		lbsslnegotiationpolicy.SetupGated,
		listenerpolicy.SetupGated,
		policyelb.SetupGated,
		proxyprotocolpolicy.SetupGated,
		lb.SetupGated,
		lblistener.SetupGated,
		lblistenercertificate.SetupGated,
		lblistenerrule.SetupGated,
		lbtargetgroup.SetupGated,
		lbtargetgroupattachment.SetupGated,
		lbtruststore.SetupGated,
		securityconfiguration.SetupGated,
		virtualcluster.SetupGated,
		applicationemrserverless.SetupGated,
		feature.SetupGated,
		projectevidently.SetupGated,
		segment.SetupGated,
		deliverystream.SetupGated,
		experimenttemplate.SetupGated,
		backup.SetupGated,
		datarepositoryassociation.SetupGated,
		lustrefilesystem.SetupGated,
		ontapfilesystem.SetupGated,
		ontapstoragevirtualmachine.SetupGated,
		ontapvolume.SetupGated,
		windowsfilesystem.SetupGated,
		alias.SetupGated,
		build.SetupGated,
		fleetgamelift.SetupGated,
		gamesessionqueue.SetupGated,
		script.SetupGated,
		vaultglacier.SetupGated,
		vaultlock.SetupGated,
		accelerator.SetupGated,
		endpointgroup.SetupGated,
		listener.SetupGated,
		catalogdatabase.SetupGated,
		catalogtable.SetupGated,
		catalogtableoptimizer.SetupGated,
		classifier.SetupGated,
		connectionglue.SetupGated,
		crawler.SetupGated,
		datacatalogencryptionsettings.SetupGated,
		job.SetupGated,
		registryglue.SetupGated,
		resourcepolicyglue.SetupGated,
		schema.SetupGated,
		securityconfigurationglue.SetupGated,
		triggerglue.SetupGated,
		userdefinedfunction.SetupGated,
		workflow.SetupGated,
		licenseassociation.SetupGated,
		roleassociation.SetupGated,
		workspacegrafana.SetupGated,
		workspaceapikey.SetupGated,
		workspacesamlconfiguration.SetupGated,
		workspaceserviceaccount.SetupGated,
		workspaceserviceaccounttoken.SetupGated,
		detector.SetupGated,
		filter.SetupGated,
		malwareprotectionplan.SetupGated,
		memberguardduty.SetupGated,
		accesskey.SetupGated,
		accountalias.SetupGated,
		accountpasswordpolicy.SetupGated,
		groupiam.SetupGated,
		groupmembership.SetupGated,
		grouppolicyattachment.SetupGated,
		instanceprofileiam.SetupGated,
		openidconnectprovider.SetupGated,
		policyiam.SetupGated,
		role.SetupGated,
		rolepolicy.SetupGated,
		rolepolicyattachment.SetupGated,
		samlprovider.SetupGated,
		servercertificate.SetupGated,
		servicelinkedrole.SetupGated,
		servicespecificcredential.SetupGated,
		signingcertificate.SetupGated,
		useriam.SetupGated,
		usergroupmembership.SetupGated,
		userloginprofile.SetupGated,
		userpolicyattachment.SetupGated,
		usersshkey.SetupGated,
		virtualmfadevice.SetupGated,
		groupidentitystore.SetupGated,
		groupmembershipidentitystore.SetupGated,
		useridentitystore.SetupGated,
		component.SetupGated,
		containerrecipe.SetupGated,
		distributionconfiguration.SetupGated,
		image.SetupGated,
		imagepipeline.SetupGated,
		imagerecipe.SetupGated,
		infrastructureconfiguration.SetupGated,
		assessmenttarget.SetupGated,
		assessmenttemplate.SetupGated,
		resourcegroup.SetupGated,
		enabler.SetupGated,
		authorizeriot.SetupGated,
		certificateiot.SetupGated,
		domainconfiguration.SetupGated,
		indexingconfiguration.SetupGated,
		loggingoptions.SetupGated,
		policyiot.SetupGated,
		policyattachment.SetupGated,
		provisioningtemplate.SetupGated,
		rolealias.SetupGated,
		thing.SetupGated,
		thinggroup.SetupGated,
		thinggroupmembership.SetupGated,
		thingprincipalattachment.SetupGated,
		thingtype.SetupGated,
		topicrule.SetupGated,
		topicruledestination.SetupGated,
		channel.SetupGated,
		recordingconfiguration.SetupGated,
		clusterkafka.SetupGated,
		clusterpolicy.SetupGated,
		configuration.SetupGated,
		replicator.SetupGated,
		scramsecretassociation.SetupGated,
		serverlesscluster.SetupGated,
		singlescramsecretassociation.SetupGated,
		vpcconnection.SetupGated,
		connector.SetupGated,
		customplugin.SetupGated,
		workerconfiguration.SetupGated,
		datasourcekendra.SetupGated,
		experience.SetupGated,
		index.SetupGated,
		querysuggestionsblocklist.SetupGated,
		thesaurus.SetupGated,
		keyspace.SetupGated,
		tablekeyspaces.SetupGated,
		streamkinesis.SetupGated,
		streamconsumer.SetupGated,
		applicationkinesisanalytics.SetupGated,
		applicationkinesisanalyticsv2.SetupGated,
		applicationsnapshot.SetupGated,
		streamkinesisvideo.SetupGated,
		aliaskms.SetupGated,
		ciphertext.SetupGated,
		externalkey.SetupGated,
		grant.SetupGated,
		key.SetupGated,
		replicaexternalkey.SetupGated,
		replicakey.SetupGated,
		datacellsfilter.SetupGated,
		datalakesettings.SetupGated,
		identitycenterconfiguration.SetupGated,
		lftag.SetupGated,
		lftagexpression.SetupGated,
		optin.SetupGated,
		permissions.SetupGated,
		resourcelakeformation.SetupGated,
		resourcelftagattachment.SetupGated,
		resourcelftags.SetupGated,
		aliaslambda.SetupGated,
		codesigningconfig.SetupGated,
		eventsourcemapping.SetupGated,
		functionlambda.SetupGated,
		functioneventinvokeconfig.SetupGated,
		functionurl.SetupGated,
		invocation.SetupGated,
		layerversion.SetupGated,
		layerversionpermission.SetupGated,
		permissionlambda.SetupGated,
		provisionedconcurrencyconfig.SetupGated,
		runtimemanagementconfig.SetupGated,
		networkconnector.SetupGated,
		imagelambdamicrovms.SetupGated,
		microvm.SetupGated,
		bot.SetupGated,
		botalias.SetupGated,
		intent.SetupGated,
		slottype.SetupGated,
		associationlicensemanager.SetupGated,
		licenseconfiguration.SetupGated,
		bucket.SetupGated,
		certificatelightsail.SetupGated,
		containerservice.SetupGated,
		disk.SetupGated,
		diskattachment.SetupGated,
		domainlightsail.SetupGated,
		domainentry.SetupGated,
		instancelightsail.SetupGated,
		instancepublicports.SetupGated,
		keypairlightsail.SetupGated,
		lblightsail.SetupGated,
		lbattachment.SetupGated,
		lbcertificate.SetupGated,
		lbstickinesspolicy.SetupGated,
		staticip.SetupGated,
		staticipattachment.SetupGated,
		geofencecollection.SetupGated,
		placeindex.SetupGated,
		routecalculator.SetupGated,
		tracker.SetupGated,
		trackerassociation.SetupGated,
		accountmacie2.SetupGated,
		classificationjob.SetupGated,
		customdataidentifier.SetupGated,
		findingsfilter.SetupGated,
		invitationacceptermacie2.SetupGated,
		membermacie2.SetupGated,
		queuemediaconvert.SetupGated,
		channelmedialive.SetupGated,
		input.SetupGated,
		inputsecuritygroup.SetupGated,
		multiplex.SetupGated,
		channelmediapackage.SetupGated,
		container.SetupGated,
		containerpolicy.SetupGated,
		acl.SetupGated,
		clustermemorydb.SetupGated,
		multiregioncluster.SetupGated,
		parametergroupmemorydb.SetupGated,
		snapshot.SetupGated,
		subnetgroupmemorydb.SetupGated,
		usermemorydb.SetupGated,
		broker.SetupGated,
		configurationmq.SetupGated,
		usermq.SetupGated,
		environmentmwaa.SetupGated,
		clusterneptune.SetupGated,
		clusterendpoint.SetupGated,
		clusterinstanceneptune.SetupGated,
		clusterparametergroupneptune.SetupGated,
		clustersnapshotneptune.SetupGated,
		eventsubscriptionneptune.SetupGated,
		globalclusterneptune.SetupGated,
		parametergroupneptune.SetupGated,
		subnetgroupneptune.SetupGated,
		containerassociation.SetupGated,
		firewall.SetupGated,
		firewallpolicy.SetupGated,
		loggingconfiguration.SetupGated,
		rulegroup.SetupGated,
		attachmentaccepter.SetupGated,
		connectattachment.SetupGated,
		connectionnetworkmanager.SetupGated,
		corenetwork.SetupGated,
		customergatewayassociation.SetupGated,
		device.SetupGated,
		globalnetwork.SetupGated,
		link.SetupGated,
		linkassociation.SetupGated,
		site.SetupGated,
		transitgatewayconnectpeerassociation.SetupGated,
		transitgatewayregistration.SetupGated,
		vpcattachment.SetupGated,
		monitor.SetupGated,
		probe.SetupGated,
		linkoam.SetupGated,
		sink.SetupGated,
		sinkpolicy.SetupGated,
		authorizevpcendpointaccess.SetupGated,
		domainopensearch.SetupGated,
		domainpolicyopensearch.SetupGated,
		domainsamloptionsopensearch.SetupGated,
		vpcendpointopensearch.SetupGated,
		accesspolicy.SetupGated,
		collection.SetupGated,
		collectiongroup.SetupGated,
		lifecyclepolicyopensearchserverless.SetupGated,
		securityconfig.SetupGated,
		securitypolicy.SetupGated,
		vpcendpointopensearchserverless.SetupGated,
		accountorganizations.SetupGated,
		delegatedadministrator.SetupGated,
		organization.SetupGated,
		organizationalunit.SetupGated,
		policyorganizations.SetupGated,
		policyattachmentorganizations.SetupGated,
		pipelineosis.SetupGated,
		apppinpoint.SetupGated,
		smschannel.SetupGated,
		pipe.SetupGated,
		providerconfig.SetupGated,
		ledger.SetupGated,
		streamqldb.SetupGated,
		groupquicksight.SetupGated,
		userquicksight.SetupGated,
		principalassociation.SetupGated,
		resourceassociation.SetupGated,
		resourceshare.SetupGated,
		resourceshareaccepter.SetupGated,
		clusterrds.SetupGated,
		clusteractivitystream.SetupGated,
		clusterendpointrds.SetupGated,
		clusterinstancerds.SetupGated,
		clusterparametergrouprds.SetupGated,
		clusterroleassociation.SetupGated,
		clustersnapshotrds.SetupGated,
		dbinstanceautomatedbackupsreplication.SetupGated,
		dbsnapshotcopy.SetupGated,
		eventsubscriptionrds.SetupGated,
		globalclusterrds.SetupGated,
		instancerds.SetupGated,
		instanceroleassociation.SetupGated,
		instancestaterds.SetupGated,
		integrationrds.SetupGated,
		optiongroup.SetupGated,
		parametergrouprds.SetupGated,
		proxy.SetupGated,
		proxydefaulttargetgroup.SetupGated,
		proxyendpoint.SetupGated,
		proxytarget.SetupGated,
		snapshotrds.SetupGated,
		subnetgrouprds.SetupGated,
		authenticationprofile.SetupGated,
		clusterredshift.SetupGated,
		endpointaccess.SetupGated,
		eventsubscriptionredshift.SetupGated,
		hsmclientcertificate.SetupGated,
		hsmconfiguration.SetupGated,
		parametergroupredshift.SetupGated,
		resourcepolicyredshift.SetupGated,
		scheduledactionredshift.SetupGated,
		snapshotcopygrant.SetupGated,
		snapshotschedule.SetupGated,
		snapshotscheduleassociation.SetupGated,
		subnetgroupredshift.SetupGated,
		usagelimit.SetupGated,
		endpointaccessredshiftserverless.SetupGated,
		redshiftserverlessnamespace.SetupGated,
		resourcepolicyredshiftserverless.SetupGated,
		snapshotredshiftserverless.SetupGated,
		usagelimitredshiftserverless.SetupGated,
		workgroupredshiftserverless.SetupGated,
		groupresourcegroups.SetupGated,
		profile.SetupGated,
		delegationset.SetupGated,
		healthcheck.SetupGated,
		hostedzonednssec.SetupGated,
		querylog.SetupGated,
		record.SetupGated,
		resolverconfig.SetupGated,
		trafficpolicy.SetupGated,
		trafficpolicyinstance.SetupGated,
		vpcassociationauthorization.SetupGated,
		zone.SetupGated,
		zoneassociation.SetupGated,
		associationroute53profiles.SetupGated,
		profileroute53profiles.SetupGated,
		resourceassociationroute53profiles.SetupGated,
		clusterroute53recoverycontrolconfig.SetupGated,
		controlpanel.SetupGated,
		routingcontrol.SetupGated,
		safetyrule.SetupGated,
		cell.SetupGated,
		readinesscheck.SetupGated,
		recoverygroup.SetupGated,
		resourceset.SetupGated,
		dnssecconfig.SetupGated,
		endpointroute53resolver.SetupGated,
		querylogconfig.SetupGated,
		querylogconfigassociation.SetupGated,
		ruleroute53resolver.SetupGated,
		ruleassociation.SetupGated,
		appmonitor.SetupGated,
		metricsdestination.SetupGated,
		buckets3.SetupGated,
		bucketabac.SetupGated,
		bucketaccelerateconfiguration.SetupGated,
		bucketacl.SetupGated,
		bucketanalyticsconfiguration.SetupGated,
		bucketcorsconfiguration.SetupGated,
		bucketintelligenttieringconfiguration.SetupGated,
		bucketinventory.SetupGated,
		bucketlifecycleconfiguration.SetupGated,
		bucketlogging.SetupGated,
		bucketmetric.SetupGated,
		bucketnotification.SetupGated,
		bucketobject.SetupGated,
		bucketobjectlockconfiguration.SetupGated,
		bucketownershipcontrols.SetupGated,
		bucketpolicy.SetupGated,
		bucketpublicaccessblock.SetupGated,
		bucketreplicationconfiguration.SetupGated,
		bucketrequestpaymentconfiguration.SetupGated,
		bucketserversideencryptionconfiguration.SetupGated,
		bucketversioning.SetupGated,
		bucketwebsiteconfiguration.SetupGated,
		directorybucket.SetupGated,
		object.SetupGated,
		objectcopy.SetupGated,
		accesspoints3control.SetupGated,
		accesspointpolicy.SetupGated,
		accountpublicaccessblock.SetupGated,
		multiregionaccesspoint.SetupGated,
		multiregionaccesspointpolicy.SetupGated,
		objectlambdaaccesspoint.SetupGated,
		objectlambdaaccesspointpolicy.SetupGated,
		storagelensconfiguration.SetupGated,
		accesspoints3files.SetupGated,
		filesystems3files.SetupGated,
		filesystempolicys3files.SetupGated,
		mounttargets3files.SetupGated,
		synchronizationconfiguration.SetupGated,
		s3tablesnamespace.SetupGated,
		tables3tables.SetupGated,
		tablebucket.SetupGated,
		tablebucketpolicy.SetupGated,
		tablebucketreplication.SetupGated,
		tablepolicy.SetupGated,
		tablereplication.SetupGated,
		indexs3vectors.SetupGated,
		vectorbucket.SetupGated,
		vectorbucketpolicy.SetupGated,
		appsagemaker.SetupGated,
		appimageconfig.SetupGated,
		coderepository.SetupGated,
		devicesagemaker.SetupGated,
		devicefleet.SetupGated,
		domainsagemaker.SetupGated,
		endpointsagemaker.SetupGated,
		endpointconfiguration.SetupGated,
		featuregroup.SetupGated,
		imagesagemaker.SetupGated,
		imageversion.SetupGated,
		mlflowtrackingserver.SetupGated,
		modelsagemaker.SetupGated,
		modelpackagegroup.SetupGated,
		modelpackagegrouppolicy.SetupGated,
		notebookinstance.SetupGated,
		notebookinstancelifecycleconfiguration.SetupGated,
		servicecatalogportfoliostatus.SetupGated,
		space.SetupGated,
		studiolifecycleconfig.SetupGated,
		userprofile.SetupGated,
		workforce.SetupGated,
		workteam.SetupGated,
		schedulescheduler.SetupGated,
		schedulegroup.SetupGated,
		discoverer.SetupGated,
		registryschemas.SetupGated,
		schemaschemas.SetupGated,
		secret.SetupGated,
		secretpolicy.SetupGated,
		secretrotation.SetupGated,
		secretversion.SetupGated,
		accountsecurityhub.SetupGated,
		actiontarget.SetupGated,
		findingaggregator.SetupGated,
		insight.SetupGated,
		inviteaccepter.SetupGated,
		membersecurityhub.SetupGated,
		productsubscription.SetupGated,
		standardssubscription.SetupGated,
		cloudformationstack.SetupGated,
		budgetresourceassociation.SetupGated,
		constraint.SetupGated,
		portfolio.SetupGated,
		portfolioshare.SetupGated,
		principalportfolioassociation.SetupGated,
		product.SetupGated,
		productportfolioassociation.SetupGated,
		provisioningartifact.SetupGated,
		serviceaction.SetupGated,
		tagoption.SetupGated,
		tagoptionresourceassociation.SetupGated,
		httpnamespace.SetupGated,
		privatednsnamespace.SetupGated,
		publicdnsnamespace.SetupGated,
		serviceservicediscovery.SetupGated,
		servicequota.SetupGated,
		activereceiptruleset.SetupGated,
		configurationset.SetupGated,
		domaindkim.SetupGated,
		domainidentity.SetupGated,
		domainmailfrom.SetupGated,
		emailidentity.SetupGated,
		eventdestination.SetupGated,
		identitynotificationtopic.SetupGated,
		identitypolicy.SetupGated,
		receiptfilter.SetupGated,
		receiptrule.SetupGated,
		receiptruleset.SetupGated,
		template.SetupGated,
		configurationsetsesv2.SetupGated,
		configurationseteventdestination.SetupGated,
		dedicatedippool.SetupGated,
		emailidentitysesv2.SetupGated,
		emailidentityfeedbackattributes.SetupGated,
		emailidentitymailfromattributes.SetupGated,
		tenant.SetupGated,
		tenantresourceassociation.SetupGated,
		activity.SetupGated,
		statemachine.SetupGated,
		protection.SetupGated,
		protectionhealthcheckassociation.SetupGated,
		signingjob.SetupGated,
		signingprofile.SetupGated,
		signingprofilepermission.SetupGated,
		platformapplication.SetupGated,
		smspreferences.SetupGated,
		topic.SetupGated,
		topicpolicy.SetupGated,
		topicsubscription.SetupGated,
		queuesqs.SetupGated,
		queuepolicy.SetupGated,
		queueredriveallowpolicy.SetupGated,
		queueredrivepolicy.SetupGated,
		activation.SetupGated,
		associationssm.SetupGated,
		defaultpatchbaseline.SetupGated,
		document.SetupGated,
		maintenancewindow.SetupGated,
		maintenancewindowtarget.SetupGated,
		maintenancewindowtask.SetupGated,
		parameter.SetupGated,
		patchbaseline.SetupGated,
		patchgroup.SetupGated,
		resourcedatasync.SetupGated,
		servicesetting.SetupGated,
		accountassignment.SetupGated,
		customermanagedpolicyattachment.SetupGated,
		instanceaccesscontrolattributes.SetupGated,
		managedpolicyattachment.SetupGated,
		permissionsboundaryattachment.SetupGated,
		permissionset.SetupGated,
		permissionsetinlinepolicy.SetupGated,
		domainswf.SetupGated,
		dbcluster.SetupGated,
		dbinstance.SetupGated,
		databasetimestreamwrite.SetupGated,
		tabletimestreamwrite.SetupGated,
		languagemodel.SetupGated,
		vocabularytranscribe.SetupGated,
		vocabularyfilter.SetupGated,
		connectortransfer.SetupGated,
		server.SetupGated,
		sshkey.SetupGated,
		tagtransfer.SetupGated,
		usertransfer.SetupGated,
		workflowtransfer.SetupGated,
		endpointverifiedaccess.SetupGated,
		groupverifiedaccess.SetupGated,
		instanceverifiedaccess.SetupGated,
		instanceloggingconfiguration.SetupGated,
		instancetrustproviderattachment.SetupGated,
		trustprovider.SetupGated,
		networkperformancemetricsubscription.SetupGated,
		accesslogsubscription.SetupGated,
		authpolicy.SetupGated,
		listenervpclattice.SetupGated,
		listenerrule.SetupGated,
		resourceconfiguration.SetupGated,
		resourcegateway.SetupGated,
		resourcepolicyvpclattice.SetupGated,
		servicevpclattice.SetupGated,
		servicenetwork.SetupGated,
		servicenetworkresourceassociation.SetupGated,
		servicenetworkserviceassociation.SetupGated,
		servicenetworkvpcassociation.SetupGated,
		targetgroup.SetupGated,
		targetgroupattachment.SetupGated,
		bytematchset.SetupGated,
		geomatchset.SetupGated,
		ipset.SetupGated,
		ratebasedrule.SetupGated,
		regexmatchset.SetupGated,
		regexpatternset.SetupGated,
		rulewaf.SetupGated,
		sizeconstraintset.SetupGated,
		sqlinjectionmatchset.SetupGated,
		webacl.SetupGated,
		xssmatchset.SetupGated,
		bytematchsetwafregional.SetupGated,
		geomatchsetwafregional.SetupGated,
		ipsetwafregional.SetupGated,
		ratebasedrulewafregional.SetupGated,
		regexmatchsetwafregional.SetupGated,
		regexpatternsetwafregional.SetupGated,
		rulewafregional.SetupGated,
		sizeconstraintsetwafregional.SetupGated,
		sqlinjectionmatchsetwafregional.SetupGated,
		webaclwafregional.SetupGated,
		xssmatchsetwafregional.SetupGated,
		ipsetwafv2.SetupGated,
		regexpatternsetwafv2.SetupGated,
		rulegroupwafv2.SetupGated,
		webaclwafv2.SetupGated,
		webaclassociation.SetupGated,
		webaclloggingconfiguration.SetupGated,
		webaclrulegroupassociation.SetupGated,
		directoryworkspaces.SetupGated,
		ipgroup.SetupGated,
		encryptionconfig.SetupGated,
		groupxray.SetupGated,
		samplingrule.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_monolith registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_monolith(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		analyzer.SetupWebhookWithManager,
		archiverule.SetupWebhookWithManager,
		alternatecontact.SetupWebhookWithManager,
		primarycontact.SetupWebhookWithManager,
		region.SetupWebhookWithManager,
		certificate.SetupWebhookWithManager,
		certificatevalidation.SetupWebhookWithManager,
		certificateacmpca.SetupWebhookWithManager,
		certificateauthority.SetupWebhookWithManager,
		certificateauthoritycertificate.SetupWebhookWithManager,
		permission.SetupWebhookWithManager,
		policy.SetupWebhookWithManager,
		registry.SetupWebhookWithManager,
		alertmanagerdefinition.SetupWebhookWithManager,
		rulegroupnamespace.SetupWebhookWithManager,
		scraper.SetupWebhookWithManager,
		workspace.SetupWebhookWithManager,
		app.SetupWebhookWithManager,
		backendenvironment.SetupWebhookWithManager,
		branch.SetupWebhookWithManager,
		webhook.SetupWebhookWithManager,
		account.SetupWebhookWithManager,
		apikey.SetupWebhookWithManager,
		authorizer.SetupWebhookWithManager,
		basepathmapping.SetupWebhookWithManager,
		clientcertificate.SetupWebhookWithManager,
		deployment.SetupWebhookWithManager,
		documentationpart.SetupWebhookWithManager,
		documentationversion.SetupWebhookWithManager,
		domainname.SetupWebhookWithManager,
		domainnameaccessassociation.SetupWebhookWithManager,
		gatewayresponse.SetupWebhookWithManager,
		integration.SetupWebhookWithManager,
		integrationresponse.SetupWebhookWithManager,
		method.SetupWebhookWithManager,
		methodresponse.SetupWebhookWithManager,
		methodsettings.SetupWebhookWithManager,
		model.SetupWebhookWithManager,
		requestvalidator.SetupWebhookWithManager,
		resource.SetupWebhookWithManager,
		restapi.SetupWebhookWithManager,
		restapipolicy.SetupWebhookWithManager,
		stage.SetupWebhookWithManager,
		usageplan.SetupWebhookWithManager,
		usageplankey.SetupWebhookWithManager,
		vpclink.SetupWebhookWithManager,
		api.SetupWebhookWithManager,
		apimapping.SetupWebhookWithManager,
		authorizerapigatewayv2.SetupWebhookWithManager,
		deploymentapigatewayv2.SetupWebhookWithManager,
		domainnameapigatewayv2.SetupWebhookWithManager,
		integrationapigatewayv2.SetupWebhookWithManager,
		integrationresponseapigatewayv2.SetupWebhookWithManager,
		modelapigatewayv2.SetupWebhookWithManager,
		route.SetupWebhookWithManager,
		routeresponse.SetupWebhookWithManager,
		routingrule.SetupWebhookWithManager,
		stageapigatewayv2.SetupWebhookWithManager,
		vpclinkapigatewayv2.SetupWebhookWithManager,
		policyappautoscaling.SetupWebhookWithManager,
		scheduledaction.SetupWebhookWithManager,
		target.SetupWebhookWithManager,
		application.SetupWebhookWithManager,
		configurationprofile.SetupWebhookWithManager,
		deploymentappconfig.SetupWebhookWithManager,
		deploymentstrategy.SetupWebhookWithManager,
		environment.SetupWebhookWithManager,
		extension.SetupWebhookWithManager,
		extensionassociation.SetupWebhookWithManager,
		hostedconfigurationversion.SetupWebhookWithManager,
		flow.SetupWebhookWithManager,
		eventintegration.SetupWebhookWithManager,
		applicationapplicationinsights.SetupWebhookWithManager,
		gatewayroute.SetupWebhookWithManager,
		mesh.SetupWebhookWithManager,
		routeappmesh.SetupWebhookWithManager,
		virtualgateway.SetupWebhookWithManager,
		virtualnode.SetupWebhookWithManager,
		virtualrouter.SetupWebhookWithManager,
		virtualservice.SetupWebhookWithManager,
		autoscalingconfigurationversion.SetupWebhookWithManager,
		connection.SetupWebhookWithManager,
		observabilityconfiguration.SetupWebhookWithManager,
		service.SetupWebhookWithManager,
		vpcconnector.SetupWebhookWithManager,
		directoryconfig.SetupWebhookWithManager,
		fleet.SetupWebhookWithManager,
		fleetstackassociation.SetupWebhookWithManager,
		imagebuilder.SetupWebhookWithManager,
		stack.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		userstackassociation.SetupWebhookWithManager,
		apicache.SetupWebhookWithManager,
		apikeyappsync.SetupWebhookWithManager,
		datasource.SetupWebhookWithManager,
		function.SetupWebhookWithManager,
		graphqlapi.SetupWebhookWithManager,
		resolver.SetupWebhookWithManager,
		database.SetupWebhookWithManager,
		datacatalog.SetupWebhookWithManager,
		namedquery.SetupWebhookWithManager,
		workgroup.SetupWebhookWithManager,
		attachment.SetupWebhookWithManager,
		autoscalinggroup.SetupWebhookWithManager,
		grouptag.SetupWebhookWithManager,
		launchconfiguration.SetupWebhookWithManager,
		lifecyclehook.SetupWebhookWithManager,
		notification.SetupWebhookWithManager,
		policyautoscaling.SetupWebhookWithManager,
		schedule.SetupWebhookWithManager,
		scalingplan.SetupWebhookWithManager,
		framework.SetupWebhookWithManager,
		globalsettings.SetupWebhookWithManager,
		logicallyairgappedvault.SetupWebhookWithManager,
		plan.SetupWebhookWithManager,
		regionsettings.SetupWebhookWithManager,
		reportplan.SetupWebhookWithManager,
		selection.SetupWebhookWithManager,
		vault.SetupWebhookWithManager,
		vaultlockconfiguration.SetupWebhookWithManager,
		vaultnotifications.SetupWebhookWithManager,
		vaultpolicy.SetupWebhookWithManager,
		computeenvironment.SetupWebhookWithManager,
		jobdefinition.SetupWebhookWithManager,
		jobqueue.SetupWebhookWithManager,
		schedulingpolicy.SetupWebhookWithManager,
		custommodel.SetupWebhookWithManager,
		evaluationjob.SetupWebhookWithManager,
		foundationmodelagreement.SetupWebhookWithManager,
		guardrail.SetupWebhookWithManager,
		guardrailversion.SetupWebhookWithManager,
		inferenceprofile.SetupWebhookWithManager,
		modelinvocationjob.SetupWebhookWithManager,
		modelinvocationloggingconfiguration.SetupWebhookWithManager,
		provisionedmodelthroughput.SetupWebhookWithManager,
		usecaseformodelaccess.SetupWebhookWithManager,
		agent.SetupWebhookWithManager,
		agentknowledgebaseassociation.SetupWebhookWithManager,
		datasourcebedrockagent.SetupWebhookWithManager,
		flowbedrockagent.SetupWebhookWithManager,
		knowledgebase.SetupWebhookWithManager,
		prompt.SetupWebhookWithManager,
		agentruntime.SetupWebhookWithManager,
		agentruntimeendpoint.SetupWebhookWithManager,
		apikeycredentialprovider.SetupWebhookWithManager,
		browser.SetupWebhookWithManager,
		browserprofile.SetupWebhookWithManager,
		codeinterpreter.SetupWebhookWithManager,
		evaluator.SetupWebhookWithManager,
		gateway.SetupWebhookWithManager,
		gatewayrule.SetupWebhookWithManager,
		gatewaytarget.SetupWebhookWithManager,
		harness.SetupWebhookWithManager,
		memory.SetupWebhookWithManager,
		memorystrategy.SetupWebhookWithManager,
		oauth2credentialprovider.SetupWebhookWithManager,
		onlineevaluationconfig.SetupWebhookWithManager,
		policybedrockagentcore.SetupWebhookWithManager,
		policyengine.SetupWebhookWithManager,
		resourcepolicy.SetupWebhookWithManager,
		tokenvaultcmk.SetupWebhookWithManager,
		workloadidentity.SetupWebhookWithManager,
		budget.SetupWebhookWithManager,
		budgetaction.SetupWebhookWithManager,
		anomalymonitor.SetupWebhookWithManager,
		voiceconnector.SetupWebhookWithManager,
		voiceconnectorgroup.SetupWebhookWithManager,
		voiceconnectorlogging.SetupWebhookWithManager,
		voiceconnectororigination.SetupWebhookWithManager,
		voiceconnectorstreaming.SetupWebhookWithManager,
		voiceconnectortermination.SetupWebhookWithManager,
		voiceconnectorterminationcredentials.SetupWebhookWithManager,
		environmentec2.SetupWebhookWithManager,
		environmentmembership.SetupWebhookWithManager,
		resourcecloudcontrol.SetupWebhookWithManager,
		stackcloudformation.SetupWebhookWithManager,
		stackset.SetupWebhookWithManager,
		stacksetinstance.SetupWebhookWithManager,
		anycastiplist.SetupWebhookWithManager,
		cachepolicy.SetupWebhookWithManager,
		distribution.SetupWebhookWithManager,
		fieldlevelencryptionconfig.SetupWebhookWithManager,
		fieldlevelencryptionprofile.SetupWebhookWithManager,
		functioncloudfront.SetupWebhookWithManager,
		keygroup.SetupWebhookWithManager,
		keyvaluestore.SetupWebhookWithManager,
		monitoringsubscription.SetupWebhookWithManager,
		originaccesscontrol.SetupWebhookWithManager,
		originaccessidentity.SetupWebhookWithManager,
		originrequestpolicy.SetupWebhookWithManager,
		publickey.SetupWebhookWithManager,
		realtimelogconfig.SetupWebhookWithManager,
		responseheaderspolicy.SetupWebhookWithManager,
		vpcorigin.SetupWebhookWithManager,
		domain.SetupWebhookWithManager,
		domainserviceaccesspolicy.SetupWebhookWithManager,
		eventdatastore.SetupWebhookWithManager,
		trail.SetupWebhookWithManager,
		compositealarm.SetupWebhookWithManager,
		dashboard.SetupWebhookWithManager,
		metricalarm.SetupWebhookWithManager,
		metricstream.SetupWebhookWithManager,
		apidestination.SetupWebhookWithManager,
		archive.SetupWebhookWithManager,
		bus.SetupWebhookWithManager,
		buspolicy.SetupWebhookWithManager,
		connectioncloudwatchevents.SetupWebhookWithManager,
		permissioncloudwatchevents.SetupWebhookWithManager,
		rule.SetupWebhookWithManager,
		targetcloudwatchevents.SetupWebhookWithManager,
		accountpolicy.SetupWebhookWithManager,
		definition.SetupWebhookWithManager,
		delivery.SetupWebhookWithManager,
		deliverydestination.SetupWebhookWithManager,
		deliverydestinationpolicy.SetupWebhookWithManager,
		deliverysource.SetupWebhookWithManager,
		destination.SetupWebhookWithManager,
		destinationpolicy.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		metricfilter.SetupWebhookWithManager,
		resourcepolicycloudwatchlogs.SetupWebhookWithManager,
		stream.SetupWebhookWithManager,
		subscriptionfilter.SetupWebhookWithManager,
		domaincodeartifact.SetupWebhookWithManager,
		domainpermissionspolicy.SetupWebhookWithManager,
		repository.SetupWebhookWithManager,
		repositorypermissionspolicy.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		reportgroup.SetupWebhookWithManager,
		sourcecredential.SetupWebhookWithManager,
		webhookcodebuild.SetupWebhookWithManager,
		approvalruletemplate.SetupWebhookWithManager,
		approvalruletemplateassociation.SetupWebhookWithManager,
		repositorycodecommit.SetupWebhookWithManager,
		trigger.SetupWebhookWithManager,
		profilinggroup.SetupWebhookWithManager,
		codepipeline.SetupWebhookWithManager,
		customactiontype.SetupWebhookWithManager,
		webhookcodepipeline.SetupWebhookWithManager,
		connectioncodestarconnections.SetupWebhookWithManager,
		host.SetupWebhookWithManager,
		notificationrule.SetupWebhookWithManager,
		cognitoidentitypoolproviderprincipaltag.SetupWebhookWithManager,
		pool.SetupWebhookWithManager,
		poolrolesattachment.SetupWebhookWithManager,
		identityprovider.SetupWebhookWithManager,
		logdeliveryconfiguration.SetupWebhookWithManager,
		resourceserver.SetupWebhookWithManager,
		riskconfiguration.SetupWebhookWithManager,
		usercognitoidp.SetupWebhookWithManager,
		usergroup.SetupWebhookWithManager,
		useringroup.SetupWebhookWithManager,
		userpool.SetupWebhookWithManager,
		userpoolclient.SetupWebhookWithManager,
		userpooldomain.SetupWebhookWithManager,
		userpooluicustomization.SetupWebhookWithManager,
		awsconfigurationrecorderstatus.SetupWebhookWithManager,
		configrule.SetupWebhookWithManager,
		configurationaggregator.SetupWebhookWithManager,
		configurationrecorder.SetupWebhookWithManager,
		conformancepack.SetupWebhookWithManager,
		deliverychannel.SetupWebhookWithManager,
		remediationconfiguration.SetupWebhookWithManager,
		botassociation.SetupWebhookWithManager,
		contactflow.SetupWebhookWithManager,
		contactflowmodule.SetupWebhookWithManager,
		hoursofoperation.SetupWebhookWithManager,
		instance.SetupWebhookWithManager,
		instancestorageconfig.SetupWebhookWithManager,
		lambdafunctionassociation.SetupWebhookWithManager,
		phonenumber.SetupWebhookWithManager,
		queue.SetupWebhookWithManager,
		quickconnect.SetupWebhookWithManager,
		routingprofile.SetupWebhookWithManager,
		securityprofile.SetupWebhookWithManager,
		userconnect.SetupWebhookWithManager,
		userhierarchystructure.SetupWebhookWithManager,
		vocabulary.SetupWebhookWithManager,
		reportdefinition.SetupWebhookWithManager,
		dataset.SetupWebhookWithManager,
		revision.SetupWebhookWithManager,
		pipeline.SetupWebhookWithManager,
		locations3.SetupWebhookWithManager,
		task.SetupWebhookWithManager,
		cluster.SetupWebhookWithManager,
		parametergroup.SetupWebhookWithManager,
		subnetgroup.SetupWebhookWithManager,
		appdeploy.SetupWebhookWithManager,
		deploymentconfig.SetupWebhookWithManager,
		deploymentgroup.SetupWebhookWithManager,
		graph.SetupWebhookWithManager,
		invitationaccepter.SetupWebhookWithManager,
		member.SetupWebhookWithManager,
		devicepool.SetupWebhookWithManager,
		instanceprofile.SetupWebhookWithManager,
		networkprofile.SetupWebhookWithManager,
		projectdevicefarm.SetupWebhookWithManager,
		testgridproject.SetupWebhookWithManager,
		upload.SetupWebhookWithManager,
		agentspace.SetupWebhookWithManager,
		asset.SetupWebhookWithManager,
		association.SetupWebhookWithManager,
		bgppeer.SetupWebhookWithManager,
		connectiondirectconnect.SetupWebhookWithManager,
		connectionassociation.SetupWebhookWithManager,
		gatewaydirectconnect.SetupWebhookWithManager,
		gatewayassociation.SetupWebhookWithManager,
		gatewayassociationproposal.SetupWebhookWithManager,
		hostedprivatevirtualinterface.SetupWebhookWithManager,
		hostedprivatevirtualinterfaceaccepter.SetupWebhookWithManager,
		hostedpublicvirtualinterface.SetupWebhookWithManager,
		hostedpublicvirtualinterfaceaccepter.SetupWebhookWithManager,
		hostedtransitvirtualinterface.SetupWebhookWithManager,
		hostedtransitvirtualinterfaceaccepter.SetupWebhookWithManager,
		lag.SetupWebhookWithManager,
		privatevirtualinterface.SetupWebhookWithManager,
		publicvirtualinterface.SetupWebhookWithManager,
		transitvirtualinterface.SetupWebhookWithManager,
		lifecyclepolicy.SetupWebhookWithManager,
		certificatedms.SetupWebhookWithManager,
		endpoint.SetupWebhookWithManager,
		eventsubscription.SetupWebhookWithManager,
		replicationinstance.SetupWebhookWithManager,
		replicationsubnetgroup.SetupWebhookWithManager,
		replicationtask.SetupWebhookWithManager,
		s3endpoint.SetupWebhookWithManager,
		clusterdocdb.SetupWebhookWithManager,
		clusterinstance.SetupWebhookWithManager,
		clusterparametergroup.SetupWebhookWithManager,
		clustersnapshot.SetupWebhookWithManager,
		eventsubscriptiondocdb.SetupWebhookWithManager,
		globalcluster.SetupWebhookWithManager,
		subnetgroupdocdb.SetupWebhookWithManager,
		conditionalforwarder.SetupWebhookWithManager,
		directory.SetupWebhookWithManager,
		shareddirectory.SetupWebhookWithManager,
		clusterdsql.SetupWebhookWithManager,
		clusterpeering.SetupWebhookWithManager,
		contributorinsights.SetupWebhookWithManager,
		globaltable.SetupWebhookWithManager,
		kinesisstreamingdestination.SetupWebhookWithManager,
		resourcepolicydynamodb.SetupWebhookWithManager,
		table.SetupWebhookWithManager,
		tableitem.SetupWebhookWithManager,
		tablereplica.SetupWebhookWithManager,
		tag.SetupWebhookWithManager,
		ami.SetupWebhookWithManager,
		amicopy.SetupWebhookWithManager,
		amilaunchpermission.SetupWebhookWithManager,
		availabilityzonegroup.SetupWebhookWithManager,
		capacityblockreservation.SetupWebhookWithManager,
		capacityreservation.SetupWebhookWithManager,
		carriergateway.SetupWebhookWithManager,
		customergateway.SetupWebhookWithManager,
		defaultnetworkacl.SetupWebhookWithManager,
		defaultroutetable.SetupWebhookWithManager,
		defaultsecuritygroup.SetupWebhookWithManager,
		defaultsubnet.SetupWebhookWithManager,
		defaultvpc.SetupWebhookWithManager,
		defaultvpcdhcpoptions.SetupWebhookWithManager,
		ebsdefaultkmskey.SetupWebhookWithManager,
		ebsencryptionbydefault.SetupWebhookWithManager,
		ebssnapshot.SetupWebhookWithManager,
		ebssnapshotcopy.SetupWebhookWithManager,
		ebssnapshotimport.SetupWebhookWithManager,
		ebsvolume.SetupWebhookWithManager,
		egressonlyinternetgateway.SetupWebhookWithManager,
		eip.SetupWebhookWithManager,
		eipassociation.SetupWebhookWithManager,
		fleetec2.SetupWebhookWithManager,
		flowlog.SetupWebhookWithManager,
		hostec2.SetupWebhookWithManager,
		instanceec2.SetupWebhookWithManager,
		instancestate.SetupWebhookWithManager,
		internetgateway.SetupWebhookWithManager,
		keypair.SetupWebhookWithManager,
		launchtemplate.SetupWebhookWithManager,
		mainroutetableassociation.SetupWebhookWithManager,
		managedprefixlist.SetupWebhookWithManager,
		managedprefixlistentry.SetupWebhookWithManager,
		natgateway.SetupWebhookWithManager,
		networkacl.SetupWebhookWithManager,
		networkaclrule.SetupWebhookWithManager,
		networkinsightsanalysis.SetupWebhookWithManager,
		networkinsightspath.SetupWebhookWithManager,
		networkinterface.SetupWebhookWithManager,
		networkinterfaceattachment.SetupWebhookWithManager,
		networkinterfacesgattachment.SetupWebhookWithManager,
		placementgroup.SetupWebhookWithManager,
		routeec2.SetupWebhookWithManager,
		routetable.SetupWebhookWithManager,
		routetableassociation.SetupWebhookWithManager,
		securitygroup.SetupWebhookWithManager,
		securitygroupegressrule.SetupWebhookWithManager,
		securitygroupingressrule.SetupWebhookWithManager,
		securitygrouprule.SetupWebhookWithManager,
		serialconsoleaccess.SetupWebhookWithManager,
		snapshotcreatevolumepermission.SetupWebhookWithManager,
		spotdatafeedsubscription.SetupWebhookWithManager,
		spotfleetrequest.SetupWebhookWithManager,
		spotinstancerequest.SetupWebhookWithManager,
		subnet.SetupWebhookWithManager,
		subnetcidrreservation.SetupWebhookWithManager,
		tagec2.SetupWebhookWithManager,
		trafficmirrorfilter.SetupWebhookWithManager,
		trafficmirrorfilterrule.SetupWebhookWithManager,
		transitgateway.SetupWebhookWithManager,
		transitgatewayconnect.SetupWebhookWithManager,
		transitgatewayconnectpeer.SetupWebhookWithManager,
		transitgatewaymulticastdomain.SetupWebhookWithManager,
		transitgatewaymulticastdomainassociation.SetupWebhookWithManager,
		transitgatewaymulticastgroupmember.SetupWebhookWithManager,
		transitgatewaymulticastgroupsource.SetupWebhookWithManager,
		transitgatewaypeeringattachment.SetupWebhookWithManager,
		transitgatewaypeeringattachmentaccepter.SetupWebhookWithManager,
		transitgatewaypolicytable.SetupWebhookWithManager,
		transitgatewayprefixlistreference.SetupWebhookWithManager,
		transitgatewayroute.SetupWebhookWithManager,
		transitgatewayroutetable.SetupWebhookWithManager,
		transitgatewayroutetableassociation.SetupWebhookWithManager,
		transitgatewayroutetablepropagation.SetupWebhookWithManager,
		transitgatewayvpcattachment.SetupWebhookWithManager,
		transitgatewayvpcattachmentaccepter.SetupWebhookWithManager,
		volumeattachment.SetupWebhookWithManager,
		vpc.SetupWebhookWithManager,
		vpcdhcpoptions.SetupWebhookWithManager,
		vpcdhcpoptionsassociation.SetupWebhookWithManager,
		vpcendpoint.SetupWebhookWithManager,
		vpcendpointconnectionaccepter.SetupWebhookWithManager,
		vpcendpointconnectionnotification.SetupWebhookWithManager,
		vpcendpointroutetableassociation.SetupWebhookWithManager,
		vpcendpointsecuritygroupassociation.SetupWebhookWithManager,
		vpcendpointservice.SetupWebhookWithManager,
		vpcendpointserviceallowedprincipal.SetupWebhookWithManager,
		vpcendpointsubnetassociation.SetupWebhookWithManager,
		vpcipam.SetupWebhookWithManager,
		vpcipampool.SetupWebhookWithManager,
		vpcipampoolcidr.SetupWebhookWithManager,
		vpcipampoolcidrallocation.SetupWebhookWithManager,
		vpcipamscope.SetupWebhookWithManager,
		vpcipv4cidrblockassociation.SetupWebhookWithManager,
		vpcipv6cidrblockassociation.SetupWebhookWithManager,
		vpcpeeringconnection.SetupWebhookWithManager,
		vpcpeeringconnectionaccepter.SetupWebhookWithManager,
		vpcpeeringconnectionoptions.SetupWebhookWithManager,
		vpnconnection.SetupWebhookWithManager,
		vpnconnectionroute.SetupWebhookWithManager,
		vpngateway.SetupWebhookWithManager,
		vpngatewayattachment.SetupWebhookWithManager,
		vpngatewayroutepropagation.SetupWebhookWithManager,
		lifecyclepolicyecr.SetupWebhookWithManager,
		pullthroughcacherule.SetupWebhookWithManager,
		registrypolicy.SetupWebhookWithManager,
		registryscanningconfiguration.SetupWebhookWithManager,
		replicationconfiguration.SetupWebhookWithManager,
		repositoryecr.SetupWebhookWithManager,
		repositorycreationtemplate.SetupWebhookWithManager,
		repositorypolicy.SetupWebhookWithManager,
		repositoryecrpublic.SetupWebhookWithManager,
		repositorypolicyecrpublic.SetupWebhookWithManager,
		accountsettingdefault.SetupWebhookWithManager,
		capacityprovider.SetupWebhookWithManager,
		clusterecs.SetupWebhookWithManager,
		clustercapacityproviders.SetupWebhookWithManager,
		serviceecs.SetupWebhookWithManager,
		taskdefinition.SetupWebhookWithManager,
		accesspoint.SetupWebhookWithManager,
		backuppolicy.SetupWebhookWithManager,
		filesystem.SetupWebhookWithManager,
		filesystempolicy.SetupWebhookWithManager,
		mounttarget.SetupWebhookWithManager,
		replicationconfigurationefs.SetupWebhookWithManager,
		accessentry.SetupWebhookWithManager,
		accesspolicyassociation.SetupWebhookWithManager,
		addon.SetupWebhookWithManager,
		capability.SetupWebhookWithManager,
		clustereks.SetupWebhookWithManager,
		clusterauth.SetupWebhookWithManager,
		fargateprofile.SetupWebhookWithManager,
		identityproviderconfig.SetupWebhookWithManager,
		nodegroup.SetupWebhookWithManager,
		podidentityassociation.SetupWebhookWithManager,
		clusterelasticache.SetupWebhookWithManager,
		globalreplicationgroup.SetupWebhookWithManager,
		parametergroupelasticache.SetupWebhookWithManager,
		replicationgroup.SetupWebhookWithManager,
		serverlesscache.SetupWebhookWithManager,
		subnetgroupelasticache.SetupWebhookWithManager,
		userelasticache.SetupWebhookWithManager,
		usergroupelasticache.SetupWebhookWithManager,
		applicationelasticbeanstalk.SetupWebhookWithManager,
		applicationversion.SetupWebhookWithManager,
		configurationtemplate.SetupWebhookWithManager,
		domainelasticsearch.SetupWebhookWithManager,
		domainpolicy.SetupWebhookWithManager,
		domainsamloptions.SetupWebhookWithManager,
		pipelineelastictranscoder.SetupWebhookWithManager,
		preset.SetupWebhookWithManager,
		appcookiestickinesspolicy.SetupWebhookWithManager,
		attachmentelb.SetupWebhookWithManager,
		backendserverpolicy.SetupWebhookWithManager,
		elb.SetupWebhookWithManager,
		lbcookiestickinesspolicy.SetupWebhookWithManager,
		lbsslnegotiationpolicy.SetupWebhookWithManager,
		listenerpolicy.SetupWebhookWithManager,
		policyelb.SetupWebhookWithManager,
		proxyprotocolpolicy.SetupWebhookWithManager,
		lb.SetupWebhookWithManager,
		lblistener.SetupWebhookWithManager,
		lblistenercertificate.SetupWebhookWithManager,
		lblistenerrule.SetupWebhookWithManager,
		lbtargetgroup.SetupWebhookWithManager,
		lbtargetgroupattachment.SetupWebhookWithManager,
		lbtruststore.SetupWebhookWithManager,
		securityconfiguration.SetupWebhookWithManager,
		virtualcluster.SetupWebhookWithManager,
		applicationemrserverless.SetupWebhookWithManager,
		feature.SetupWebhookWithManager,
		projectevidently.SetupWebhookWithManager,
		segment.SetupWebhookWithManager,
		deliverystream.SetupWebhookWithManager,
		experimenttemplate.SetupWebhookWithManager,
		backup.SetupWebhookWithManager,
		datarepositoryassociation.SetupWebhookWithManager,
		lustrefilesystem.SetupWebhookWithManager,
		ontapfilesystem.SetupWebhookWithManager,
		ontapstoragevirtualmachine.SetupWebhookWithManager,
		ontapvolume.SetupWebhookWithManager,
		windowsfilesystem.SetupWebhookWithManager,
		alias.SetupWebhookWithManager,
		build.SetupWebhookWithManager,
		fleetgamelift.SetupWebhookWithManager,
		gamesessionqueue.SetupWebhookWithManager,
		script.SetupWebhookWithManager,
		vaultglacier.SetupWebhookWithManager,
		vaultlock.SetupWebhookWithManager,
		accelerator.SetupWebhookWithManager,
		endpointgroup.SetupWebhookWithManager,
		listener.SetupWebhookWithManager,
		catalogdatabase.SetupWebhookWithManager,
		catalogtable.SetupWebhookWithManager,
		catalogtableoptimizer.SetupWebhookWithManager,
		classifier.SetupWebhookWithManager,
		connectionglue.SetupWebhookWithManager,
		crawler.SetupWebhookWithManager,
		datacatalogencryptionsettings.SetupWebhookWithManager,
		job.SetupWebhookWithManager,
		registryglue.SetupWebhookWithManager,
		resourcepolicyglue.SetupWebhookWithManager,
		schema.SetupWebhookWithManager,
		securityconfigurationglue.SetupWebhookWithManager,
		triggerglue.SetupWebhookWithManager,
		userdefinedfunction.SetupWebhookWithManager,
		workflow.SetupWebhookWithManager,
		licenseassociation.SetupWebhookWithManager,
		roleassociation.SetupWebhookWithManager,
		workspacegrafana.SetupWebhookWithManager,
		workspaceapikey.SetupWebhookWithManager,
		workspacesamlconfiguration.SetupWebhookWithManager,
		workspaceserviceaccount.SetupWebhookWithManager,
		workspaceserviceaccounttoken.SetupWebhookWithManager,
		detector.SetupWebhookWithManager,
		filter.SetupWebhookWithManager,
		malwareprotectionplan.SetupWebhookWithManager,
		memberguardduty.SetupWebhookWithManager,
		accesskey.SetupWebhookWithManager,
		accountalias.SetupWebhookWithManager,
		accountpasswordpolicy.SetupWebhookWithManager,
		groupiam.SetupWebhookWithManager,
		groupmembership.SetupWebhookWithManager,
		grouppolicyattachment.SetupWebhookWithManager,
		instanceprofileiam.SetupWebhookWithManager,
		openidconnectprovider.SetupWebhookWithManager,
		policyiam.SetupWebhookWithManager,
		role.SetupWebhookWithManager,
		rolepolicy.SetupWebhookWithManager,
		rolepolicyattachment.SetupWebhookWithManager,
		samlprovider.SetupWebhookWithManager,
		servercertificate.SetupWebhookWithManager,
		servicelinkedrole.SetupWebhookWithManager,
		servicespecificcredential.SetupWebhookWithManager,
		signingcertificate.SetupWebhookWithManager,
		useriam.SetupWebhookWithManager,
		usergroupmembership.SetupWebhookWithManager,
		userloginprofile.SetupWebhookWithManager,
		userpolicyattachment.SetupWebhookWithManager,
		usersshkey.SetupWebhookWithManager,
		virtualmfadevice.SetupWebhookWithManager,
		groupidentitystore.SetupWebhookWithManager,
		groupmembershipidentitystore.SetupWebhookWithManager,
		useridentitystore.SetupWebhookWithManager,
		component.SetupWebhookWithManager,
		containerrecipe.SetupWebhookWithManager,
		distributionconfiguration.SetupWebhookWithManager,
		image.SetupWebhookWithManager,
		imagepipeline.SetupWebhookWithManager,
		imagerecipe.SetupWebhookWithManager,
		infrastructureconfiguration.SetupWebhookWithManager,
		assessmenttarget.SetupWebhookWithManager,
		assessmenttemplate.SetupWebhookWithManager,
		resourcegroup.SetupWebhookWithManager,
		enabler.SetupWebhookWithManager,
		authorizeriot.SetupWebhookWithManager,
		certificateiot.SetupWebhookWithManager,
		domainconfiguration.SetupWebhookWithManager,
		indexingconfiguration.SetupWebhookWithManager,
		loggingoptions.SetupWebhookWithManager,
		policyiot.SetupWebhookWithManager,
		policyattachment.SetupWebhookWithManager,
		provisioningtemplate.SetupWebhookWithManager,
		rolealias.SetupWebhookWithManager,
		thing.SetupWebhookWithManager,
		thinggroup.SetupWebhookWithManager,
		thinggroupmembership.SetupWebhookWithManager,
		thingprincipalattachment.SetupWebhookWithManager,
		thingtype.SetupWebhookWithManager,
		topicrule.SetupWebhookWithManager,
		topicruledestination.SetupWebhookWithManager,
		channel.SetupWebhookWithManager,
		recordingconfiguration.SetupWebhookWithManager,
		clusterkafka.SetupWebhookWithManager,
		clusterpolicy.SetupWebhookWithManager,
		configuration.SetupWebhookWithManager,
		replicator.SetupWebhookWithManager,
		scramsecretassociation.SetupWebhookWithManager,
		serverlesscluster.SetupWebhookWithManager,
		singlescramsecretassociation.SetupWebhookWithManager,
		vpcconnection.SetupWebhookWithManager,
		connector.SetupWebhookWithManager,
		customplugin.SetupWebhookWithManager,
		workerconfiguration.SetupWebhookWithManager,
		datasourcekendra.SetupWebhookWithManager,
		experience.SetupWebhookWithManager,
		index.SetupWebhookWithManager,
		querysuggestionsblocklist.SetupWebhookWithManager,
		thesaurus.SetupWebhookWithManager,
		keyspace.SetupWebhookWithManager,
		tablekeyspaces.SetupWebhookWithManager,
		streamkinesis.SetupWebhookWithManager,
		streamconsumer.SetupWebhookWithManager,
		applicationkinesisanalytics.SetupWebhookWithManager,
		applicationkinesisanalyticsv2.SetupWebhookWithManager,
		applicationsnapshot.SetupWebhookWithManager,
		streamkinesisvideo.SetupWebhookWithManager,
		aliaskms.SetupWebhookWithManager,
		ciphertext.SetupWebhookWithManager,
		externalkey.SetupWebhookWithManager,
		grant.SetupWebhookWithManager,
		key.SetupWebhookWithManager,
		replicaexternalkey.SetupWebhookWithManager,
		replicakey.SetupWebhookWithManager,
		datacellsfilter.SetupWebhookWithManager,
		datalakesettings.SetupWebhookWithManager,
		identitycenterconfiguration.SetupWebhookWithManager,
		lftag.SetupWebhookWithManager,
		lftagexpression.SetupWebhookWithManager,
		optin.SetupWebhookWithManager,
		permissions.SetupWebhookWithManager,
		resourcelakeformation.SetupWebhookWithManager,
		resourcelftagattachment.SetupWebhookWithManager,
		resourcelftags.SetupWebhookWithManager,
		aliaslambda.SetupWebhookWithManager,
		codesigningconfig.SetupWebhookWithManager,
		eventsourcemapping.SetupWebhookWithManager,
		functionlambda.SetupWebhookWithManager,
		functioneventinvokeconfig.SetupWebhookWithManager,
		functionurl.SetupWebhookWithManager,
		invocation.SetupWebhookWithManager,
		layerversion.SetupWebhookWithManager,
		layerversionpermission.SetupWebhookWithManager,
		permissionlambda.SetupWebhookWithManager,
		provisionedconcurrencyconfig.SetupWebhookWithManager,
		runtimemanagementconfig.SetupWebhookWithManager,
		networkconnector.SetupWebhookWithManager,
		imagelambdamicrovms.SetupWebhookWithManager,
		microvm.SetupWebhookWithManager,
		bot.SetupWebhookWithManager,
		botalias.SetupWebhookWithManager,
		intent.SetupWebhookWithManager,
		slottype.SetupWebhookWithManager,
		associationlicensemanager.SetupWebhookWithManager,
		licenseconfiguration.SetupWebhookWithManager,
		bucket.SetupWebhookWithManager,
		certificatelightsail.SetupWebhookWithManager,
		containerservice.SetupWebhookWithManager,
		disk.SetupWebhookWithManager,
		diskattachment.SetupWebhookWithManager,
		domainlightsail.SetupWebhookWithManager,
		domainentry.SetupWebhookWithManager,
		instancelightsail.SetupWebhookWithManager,
		instancepublicports.SetupWebhookWithManager,
		keypairlightsail.SetupWebhookWithManager,
		lblightsail.SetupWebhookWithManager,
		lbattachment.SetupWebhookWithManager,
		lbcertificate.SetupWebhookWithManager,
		lbstickinesspolicy.SetupWebhookWithManager,
		staticip.SetupWebhookWithManager,
		staticipattachment.SetupWebhookWithManager,
		geofencecollection.SetupWebhookWithManager,
		placeindex.SetupWebhookWithManager,
		routecalculator.SetupWebhookWithManager,
		tracker.SetupWebhookWithManager,
		trackerassociation.SetupWebhookWithManager,
		accountmacie2.SetupWebhookWithManager,
		classificationjob.SetupWebhookWithManager,
		customdataidentifier.SetupWebhookWithManager,
		findingsfilter.SetupWebhookWithManager,
		invitationacceptermacie2.SetupWebhookWithManager,
		membermacie2.SetupWebhookWithManager,
		queuemediaconvert.SetupWebhookWithManager,
		channelmedialive.SetupWebhookWithManager,
		input.SetupWebhookWithManager,
		inputsecuritygroup.SetupWebhookWithManager,
		multiplex.SetupWebhookWithManager,
		channelmediapackage.SetupWebhookWithManager,
		container.SetupWebhookWithManager,
		containerpolicy.SetupWebhookWithManager,
		acl.SetupWebhookWithManager,
		clustermemorydb.SetupWebhookWithManager,
		multiregioncluster.SetupWebhookWithManager,
		parametergroupmemorydb.SetupWebhookWithManager,
		snapshot.SetupWebhookWithManager,
		subnetgroupmemorydb.SetupWebhookWithManager,
		usermemorydb.SetupWebhookWithManager,
		broker.SetupWebhookWithManager,
		configurationmq.SetupWebhookWithManager,
		usermq.SetupWebhookWithManager,
		environmentmwaa.SetupWebhookWithManager,
		clusterneptune.SetupWebhookWithManager,
		clusterendpoint.SetupWebhookWithManager,
		clusterinstanceneptune.SetupWebhookWithManager,
		clusterparametergroupneptune.SetupWebhookWithManager,
		clustersnapshotneptune.SetupWebhookWithManager,
		eventsubscriptionneptune.SetupWebhookWithManager,
		globalclusterneptune.SetupWebhookWithManager,
		parametergroupneptune.SetupWebhookWithManager,
		subnetgroupneptune.SetupWebhookWithManager,
		containerassociation.SetupWebhookWithManager,
		firewall.SetupWebhookWithManager,
		firewallpolicy.SetupWebhookWithManager,
		loggingconfiguration.SetupWebhookWithManager,
		rulegroup.SetupWebhookWithManager,
		attachmentaccepter.SetupWebhookWithManager,
		connectattachment.SetupWebhookWithManager,
		connectionnetworkmanager.SetupWebhookWithManager,
		corenetwork.SetupWebhookWithManager,
		customergatewayassociation.SetupWebhookWithManager,
		device.SetupWebhookWithManager,
		globalnetwork.SetupWebhookWithManager,
		link.SetupWebhookWithManager,
		linkassociation.SetupWebhookWithManager,
		site.SetupWebhookWithManager,
		transitgatewayconnectpeerassociation.SetupWebhookWithManager,
		transitgatewayregistration.SetupWebhookWithManager,
		vpcattachment.SetupWebhookWithManager,
		monitor.SetupWebhookWithManager,
		probe.SetupWebhookWithManager,
		linkoam.SetupWebhookWithManager,
		sink.SetupWebhookWithManager,
		sinkpolicy.SetupWebhookWithManager,
		authorizevpcendpointaccess.SetupWebhookWithManager,
		domainopensearch.SetupWebhookWithManager,
		domainpolicyopensearch.SetupWebhookWithManager,
		domainsamloptionsopensearch.SetupWebhookWithManager,
		vpcendpointopensearch.SetupWebhookWithManager,
		accesspolicy.SetupWebhookWithManager,
		collection.SetupWebhookWithManager,
		collectiongroup.SetupWebhookWithManager,
		lifecyclepolicyopensearchserverless.SetupWebhookWithManager,
		securityconfig.SetupWebhookWithManager,
		securitypolicy.SetupWebhookWithManager,
		vpcendpointopensearchserverless.SetupWebhookWithManager,
		accountorganizations.SetupWebhookWithManager,
		delegatedadministrator.SetupWebhookWithManager,
		organization.SetupWebhookWithManager,
		organizationalunit.SetupWebhookWithManager,
		policyorganizations.SetupWebhookWithManager,
		policyattachmentorganizations.SetupWebhookWithManager,
		pipelineosis.SetupWebhookWithManager,
		apppinpoint.SetupWebhookWithManager,
		smschannel.SetupWebhookWithManager,
		pipe.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		ledger.SetupWebhookWithManager,
		streamqldb.SetupWebhookWithManager,
		groupquicksight.SetupWebhookWithManager,
		userquicksight.SetupWebhookWithManager,
		principalassociation.SetupWebhookWithManager,
		resourceassociation.SetupWebhookWithManager,
		resourceshare.SetupWebhookWithManager,
		resourceshareaccepter.SetupWebhookWithManager,
		clusterrds.SetupWebhookWithManager,
		clusteractivitystream.SetupWebhookWithManager,
		clusterendpointrds.SetupWebhookWithManager,
		clusterinstancerds.SetupWebhookWithManager,
		clusterparametergrouprds.SetupWebhookWithManager,
		clusterroleassociation.SetupWebhookWithManager,
		clustersnapshotrds.SetupWebhookWithManager,
		dbinstanceautomatedbackupsreplication.SetupWebhookWithManager,
		dbsnapshotcopy.SetupWebhookWithManager,
		eventsubscriptionrds.SetupWebhookWithManager,
		globalclusterrds.SetupWebhookWithManager,
		instancerds.SetupWebhookWithManager,
		instanceroleassociation.SetupWebhookWithManager,
		instancestaterds.SetupWebhookWithManager,
		integrationrds.SetupWebhookWithManager,
		optiongroup.SetupWebhookWithManager,
		parametergrouprds.SetupWebhookWithManager,
		proxy.SetupWebhookWithManager,
		proxydefaulttargetgroup.SetupWebhookWithManager,
		proxyendpoint.SetupWebhookWithManager,
		proxytarget.SetupWebhookWithManager,
		snapshotrds.SetupWebhookWithManager,
		subnetgrouprds.SetupWebhookWithManager,
		authenticationprofile.SetupWebhookWithManager,
		clusterredshift.SetupWebhookWithManager,
		endpointaccess.SetupWebhookWithManager,
		eventsubscriptionredshift.SetupWebhookWithManager,
		hsmclientcertificate.SetupWebhookWithManager,
		hsmconfiguration.SetupWebhookWithManager,
		parametergroupredshift.SetupWebhookWithManager,
		resourcepolicyredshift.SetupWebhookWithManager,
		scheduledactionredshift.SetupWebhookWithManager,
		snapshotcopygrant.SetupWebhookWithManager,
		snapshotschedule.SetupWebhookWithManager,
		snapshotscheduleassociation.SetupWebhookWithManager,
		subnetgroupredshift.SetupWebhookWithManager,
		usagelimit.SetupWebhookWithManager,
		endpointaccessredshiftserverless.SetupWebhookWithManager,
		redshiftserverlessnamespace.SetupWebhookWithManager,
		resourcepolicyredshiftserverless.SetupWebhookWithManager,
		snapshotredshiftserverless.SetupWebhookWithManager,
		usagelimitredshiftserverless.SetupWebhookWithManager,
		workgroupredshiftserverless.SetupWebhookWithManager,
		groupresourcegroups.SetupWebhookWithManager,
		profile.SetupWebhookWithManager,
		delegationset.SetupWebhookWithManager,
		healthcheck.SetupWebhookWithManager,
		hostedzonednssec.SetupWebhookWithManager,
		querylog.SetupWebhookWithManager,
		record.SetupWebhookWithManager,
		resolverconfig.SetupWebhookWithManager,
		trafficpolicy.SetupWebhookWithManager,
		trafficpolicyinstance.SetupWebhookWithManager,
		vpcassociationauthorization.SetupWebhookWithManager,
		zone.SetupWebhookWithManager,
		zoneassociation.SetupWebhookWithManager,
		associationroute53profiles.SetupWebhookWithManager,
		profileroute53profiles.SetupWebhookWithManager,
		resourceassociationroute53profiles.SetupWebhookWithManager,
		clusterroute53recoverycontrolconfig.SetupWebhookWithManager,
		controlpanel.SetupWebhookWithManager,
		routingcontrol.SetupWebhookWithManager,
		safetyrule.SetupWebhookWithManager,
		cell.SetupWebhookWithManager,
		readinesscheck.SetupWebhookWithManager,
		recoverygroup.SetupWebhookWithManager,
		resourceset.SetupWebhookWithManager,
		dnssecconfig.SetupWebhookWithManager,
		endpointroute53resolver.SetupWebhookWithManager,
		querylogconfig.SetupWebhookWithManager,
		querylogconfigassociation.SetupWebhookWithManager,
		ruleroute53resolver.SetupWebhookWithManager,
		ruleassociation.SetupWebhookWithManager,
		appmonitor.SetupWebhookWithManager,
		metricsdestination.SetupWebhookWithManager,
		buckets3.SetupWebhookWithManager,
		bucketabac.SetupWebhookWithManager,
		bucketaccelerateconfiguration.SetupWebhookWithManager,
		bucketacl.SetupWebhookWithManager,
		bucketanalyticsconfiguration.SetupWebhookWithManager,
		bucketcorsconfiguration.SetupWebhookWithManager,
		bucketintelligenttieringconfiguration.SetupWebhookWithManager,
		bucketinventory.SetupWebhookWithManager,
		bucketlifecycleconfiguration.SetupWebhookWithManager,
		bucketlogging.SetupWebhookWithManager,
		bucketmetric.SetupWebhookWithManager,
		bucketnotification.SetupWebhookWithManager,
		bucketobject.SetupWebhookWithManager,
		bucketobjectlockconfiguration.SetupWebhookWithManager,
		bucketownershipcontrols.SetupWebhookWithManager,
		bucketpolicy.SetupWebhookWithManager,
		bucketpublicaccessblock.SetupWebhookWithManager,
		bucketreplicationconfiguration.SetupWebhookWithManager,
		bucketrequestpaymentconfiguration.SetupWebhookWithManager,
		bucketserversideencryptionconfiguration.SetupWebhookWithManager,
		bucketversioning.SetupWebhookWithManager,
		bucketwebsiteconfiguration.SetupWebhookWithManager,
		directorybucket.SetupWebhookWithManager,
		object.SetupWebhookWithManager,
		objectcopy.SetupWebhookWithManager,
		accesspoints3control.SetupWebhookWithManager,
		accesspointpolicy.SetupWebhookWithManager,
		accountpublicaccessblock.SetupWebhookWithManager,
		multiregionaccesspoint.SetupWebhookWithManager,
		multiregionaccesspointpolicy.SetupWebhookWithManager,
		objectlambdaaccesspoint.SetupWebhookWithManager,
		objectlambdaaccesspointpolicy.SetupWebhookWithManager,
		storagelensconfiguration.SetupWebhookWithManager,
		accesspoints3files.SetupWebhookWithManager,
		filesystems3files.SetupWebhookWithManager,
		filesystempolicys3files.SetupWebhookWithManager,
		mounttargets3files.SetupWebhookWithManager,
		synchronizationconfiguration.SetupWebhookWithManager,
		s3tablesnamespace.SetupWebhookWithManager,
		tables3tables.SetupWebhookWithManager,
		tablebucket.SetupWebhookWithManager,
		tablebucketpolicy.SetupWebhookWithManager,
		tablebucketreplication.SetupWebhookWithManager,
		tablepolicy.SetupWebhookWithManager,
		tablereplication.SetupWebhookWithManager,
		indexs3vectors.SetupWebhookWithManager,
		vectorbucket.SetupWebhookWithManager,
		vectorbucketpolicy.SetupWebhookWithManager,
		appsagemaker.SetupWebhookWithManager,
		appimageconfig.SetupWebhookWithManager,
		coderepository.SetupWebhookWithManager,
		devicesagemaker.SetupWebhookWithManager,
		devicefleet.SetupWebhookWithManager,
		domainsagemaker.SetupWebhookWithManager,
		endpointsagemaker.SetupWebhookWithManager,
		endpointconfiguration.SetupWebhookWithManager,
		featuregroup.SetupWebhookWithManager,
		imagesagemaker.SetupWebhookWithManager,
		imageversion.SetupWebhookWithManager,
		mlflowtrackingserver.SetupWebhookWithManager,
		modelsagemaker.SetupWebhookWithManager,
		modelpackagegroup.SetupWebhookWithManager,
		modelpackagegrouppolicy.SetupWebhookWithManager,
		notebookinstance.SetupWebhookWithManager,
		notebookinstancelifecycleconfiguration.SetupWebhookWithManager,
		servicecatalogportfoliostatus.SetupWebhookWithManager,
		space.SetupWebhookWithManager,
		studiolifecycleconfig.SetupWebhookWithManager,
		userprofile.SetupWebhookWithManager,
		workforce.SetupWebhookWithManager,
		workteam.SetupWebhookWithManager,
		schedulescheduler.SetupWebhookWithManager,
		schedulegroup.SetupWebhookWithManager,
		discoverer.SetupWebhookWithManager,
		registryschemas.SetupWebhookWithManager,
		schemaschemas.SetupWebhookWithManager,
		secret.SetupWebhookWithManager,
		secretpolicy.SetupWebhookWithManager,
		secretrotation.SetupWebhookWithManager,
		secretversion.SetupWebhookWithManager,
		accountsecurityhub.SetupWebhookWithManager,
		actiontarget.SetupWebhookWithManager,
		findingaggregator.SetupWebhookWithManager,
		insight.SetupWebhookWithManager,
		inviteaccepter.SetupWebhookWithManager,
		membersecurityhub.SetupWebhookWithManager,
		productsubscription.SetupWebhookWithManager,
		standardssubscription.SetupWebhookWithManager,
		cloudformationstack.SetupWebhookWithManager,
		budgetresourceassociation.SetupWebhookWithManager,
		constraint.SetupWebhookWithManager,
		portfolio.SetupWebhookWithManager,
		portfolioshare.SetupWebhookWithManager,
		principalportfolioassociation.SetupWebhookWithManager,
		product.SetupWebhookWithManager,
		productportfolioassociation.SetupWebhookWithManager,
		provisioningartifact.SetupWebhookWithManager,
		serviceaction.SetupWebhookWithManager,
		tagoption.SetupWebhookWithManager,
		tagoptionresourceassociation.SetupWebhookWithManager,
		httpnamespace.SetupWebhookWithManager,
		privatednsnamespace.SetupWebhookWithManager,
		publicdnsnamespace.SetupWebhookWithManager,
		serviceservicediscovery.SetupWebhookWithManager,
		servicequota.SetupWebhookWithManager,
		activereceiptruleset.SetupWebhookWithManager,
		configurationset.SetupWebhookWithManager,
		domaindkim.SetupWebhookWithManager,
		domainidentity.SetupWebhookWithManager,
		domainmailfrom.SetupWebhookWithManager,
		emailidentity.SetupWebhookWithManager,
		eventdestination.SetupWebhookWithManager,
		identitynotificationtopic.SetupWebhookWithManager,
		identitypolicy.SetupWebhookWithManager,
		receiptfilter.SetupWebhookWithManager,
		receiptrule.SetupWebhookWithManager,
		receiptruleset.SetupWebhookWithManager,
		template.SetupWebhookWithManager,
		configurationsetsesv2.SetupWebhookWithManager,
		configurationseteventdestination.SetupWebhookWithManager,
		dedicatedippool.SetupWebhookWithManager,
		emailidentitysesv2.SetupWebhookWithManager,
		emailidentityfeedbackattributes.SetupWebhookWithManager,
		emailidentitymailfromattributes.SetupWebhookWithManager,
		tenant.SetupWebhookWithManager,
		tenantresourceassociation.SetupWebhookWithManager,
		activity.SetupWebhookWithManager,
		statemachine.SetupWebhookWithManager,
		protection.SetupWebhookWithManager,
		protectionhealthcheckassociation.SetupWebhookWithManager,
		signingjob.SetupWebhookWithManager,
		signingprofile.SetupWebhookWithManager,
		signingprofilepermission.SetupWebhookWithManager,
		platformapplication.SetupWebhookWithManager,
		smspreferences.SetupWebhookWithManager,
		topic.SetupWebhookWithManager,
		topicpolicy.SetupWebhookWithManager,
		topicsubscription.SetupWebhookWithManager,
		queuesqs.SetupWebhookWithManager,
		queuepolicy.SetupWebhookWithManager,
		queueredriveallowpolicy.SetupWebhookWithManager,
		queueredrivepolicy.SetupWebhookWithManager,
		activation.SetupWebhookWithManager,
		associationssm.SetupWebhookWithManager,
		defaultpatchbaseline.SetupWebhookWithManager,
		document.SetupWebhookWithManager,
		maintenancewindow.SetupWebhookWithManager,
		maintenancewindowtarget.SetupWebhookWithManager,
		maintenancewindowtask.SetupWebhookWithManager,
		parameter.SetupWebhookWithManager,
		patchbaseline.SetupWebhookWithManager,
		patchgroup.SetupWebhookWithManager,
		resourcedatasync.SetupWebhookWithManager,
		servicesetting.SetupWebhookWithManager,
		accountassignment.SetupWebhookWithManager,
		customermanagedpolicyattachment.SetupWebhookWithManager,
		instanceaccesscontrolattributes.SetupWebhookWithManager,
		managedpolicyattachment.SetupWebhookWithManager,
		permissionsboundaryattachment.SetupWebhookWithManager,
		permissionset.SetupWebhookWithManager,
		permissionsetinlinepolicy.SetupWebhookWithManager,
		domainswf.SetupWebhookWithManager,
		dbcluster.SetupWebhookWithManager,
		dbinstance.SetupWebhookWithManager,
		databasetimestreamwrite.SetupWebhookWithManager,
		tabletimestreamwrite.SetupWebhookWithManager,
		languagemodel.SetupWebhookWithManager,
		vocabularytranscribe.SetupWebhookWithManager,
		vocabularyfilter.SetupWebhookWithManager,
		connectortransfer.SetupWebhookWithManager,
		server.SetupWebhookWithManager,
		sshkey.SetupWebhookWithManager,
		tagtransfer.SetupWebhookWithManager,
		usertransfer.SetupWebhookWithManager,
		workflowtransfer.SetupWebhookWithManager,
		endpointverifiedaccess.SetupWebhookWithManager,
		groupverifiedaccess.SetupWebhookWithManager,
		instanceverifiedaccess.SetupWebhookWithManager,
		instanceloggingconfiguration.SetupWebhookWithManager,
		instancetrustproviderattachment.SetupWebhookWithManager,
		trustprovider.SetupWebhookWithManager,
		networkperformancemetricsubscription.SetupWebhookWithManager,
		accesslogsubscription.SetupWebhookWithManager,
		authpolicy.SetupWebhookWithManager,
		listenervpclattice.SetupWebhookWithManager,
		listenerrule.SetupWebhookWithManager,
		resourceconfiguration.SetupWebhookWithManager,
		resourcegateway.SetupWebhookWithManager,
		resourcepolicyvpclattice.SetupWebhookWithManager,
		servicevpclattice.SetupWebhookWithManager,
		servicenetwork.SetupWebhookWithManager,
		servicenetworkresourceassociation.SetupWebhookWithManager,
		servicenetworkserviceassociation.SetupWebhookWithManager,
		servicenetworkvpcassociation.SetupWebhookWithManager,
		targetgroup.SetupWebhookWithManager,
		targetgroupattachment.SetupWebhookWithManager,
		bytematchset.SetupWebhookWithManager,
		geomatchset.SetupWebhookWithManager,
		ipset.SetupWebhookWithManager,
		ratebasedrule.SetupWebhookWithManager,
		regexmatchset.SetupWebhookWithManager,
		regexpatternset.SetupWebhookWithManager,
		rulewaf.SetupWebhookWithManager,
		sizeconstraintset.SetupWebhookWithManager,
		sqlinjectionmatchset.SetupWebhookWithManager,
		webacl.SetupWebhookWithManager,
		xssmatchset.SetupWebhookWithManager,
		bytematchsetwafregional.SetupWebhookWithManager,
		geomatchsetwafregional.SetupWebhookWithManager,
		ipsetwafregional.SetupWebhookWithManager,
		ratebasedrulewafregional.SetupWebhookWithManager,
		regexmatchsetwafregional.SetupWebhookWithManager,
		regexpatternsetwafregional.SetupWebhookWithManager,
		rulewafregional.SetupWebhookWithManager,
		sizeconstraintsetwafregional.SetupWebhookWithManager,
		sqlinjectionmatchsetwafregional.SetupWebhookWithManager,
		webaclwafregional.SetupWebhookWithManager,
		xssmatchsetwafregional.SetupWebhookWithManager,
		ipsetwafv2.SetupWebhookWithManager,
		regexpatternsetwafv2.SetupWebhookWithManager,
		rulegroupwafv2.SetupWebhookWithManager,
		webaclwafv2.SetupWebhookWithManager,
		webaclassociation.SetupWebhookWithManager,
		webaclloggingconfiguration.SetupWebhookWithManager,
		webaclrulegroupassociation.SetupWebhookWithManager,
		directoryworkspaces.SetupWebhookWithManager,
		ipgroup.SetupWebhookWithManager,
		encryptionconfig.SetupWebhookWithManager,
		groupxray.SetupWebhookWithManager,
		samplingrule.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}

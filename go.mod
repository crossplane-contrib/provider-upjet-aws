// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

module github.com/upbound/provider-aws/v2

go 1.27.5

tool golang.org/x/tools/cmd/goimports

require (
	dario.cat/mergo v1.0.2
	github.com/alecthomas/kingpin/v2 v2.4.0
	github.com/aws/aws-sdk-go-v2 v1.49.1
	github.com/aws/aws-sdk-go-v2/config v1.33.30
	github.com/aws/aws-sdk-go-v2/credentials v1.21.11
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13
	github.com/aws/aws-sdk-go-v2/service/eks v1.107.1
	github.com/aws/aws-sdk-go-v2/service/sts v1.56.1
	github.com/aws/smithy-go v1.30.0
	github.com/crossplane/crossplane-runtime/v2 v2.5.0
	github.com/crossplane/crossplane-tools v0.0.0-20260719180100-659f1dc036c5
	github.com/crossplane/crossplane/apis/v2 v2.5.0
	github.com/crossplane/upjet/v2 v2.5.1-0.20261207115706-4f0ed97a93f0
	github.com/go-ini/ini v1.46.0
	github.com/google/go-cmp v0.7.0
	github.com/hashicorp/aws-sdk-go-base/v2 v2.0.0-beta.76
	github.com/hashicorp/awspolicyequivalence v1.8.0
	github.com/hashicorp/terraform-json v0.29.0
	github.com/hashicorp/terraform-plugin-framework v1.19.0
	github.com/hashicorp/terraform-plugin-go v0.31.0
	github.com/hashicorp/terraform-plugin-sdk/v2 v2.40.1
	github.com/hashicorp/terraform-provider-aws v0.0.0-00010101000000-000000000000
	github.com/json-iterator/go v1.1.12
	github.com/pkg/errors v0.9.1
	golang.org/x/sync v0.25.0
	google.golang.org/grpc v1.85.0-dev.0.20260825072537-93e31b48545e
	gopkg.in/yaml.v3 v3.0.1
	k8s.io/api v0.37.4
	k8s.io/apiextensions-apiserver v0.37.4
	k8s.io/apimachinery v0.37.4
	k8s.io/client-go v0.37.4
	k8s.io/utils v0.0.0-20260707023825-cf1189d6abe3
	sigs.k8s.io/controller-runtime v0.25.3
	sigs.k8s.io/controller-tools v0.23.0
	sigs.k8s.io/randfill v1.0.0
)

require (
	cloud.google.com/go v0.123.0 // indirect
	github.com/ProtonMail/go-crypto v1.5.2 // indirect
	github.com/YakDriver/go-version v0.2.0 // indirect
	github.com/YakDriver/regexache v0.25.0 // indirect
	github.com/YakDriver/smarterr v0.10.0 // indirect
	github.com/agext/levenshtein v1.2.3 // indirect
	github.com/alecthomas/units v0.0.0-20240927000941-0f3dac36c52b // indirect
	github.com/antchfx/htmlquery v1.2.4 // indirect
	github.com/antchfx/xpath v1.3.6 // indirect
	github.com/apparentlymart/go-textseg/v15 v15.0.0 // indirect
	github.com/apparentlymart/go-textseg/v17 v17.0.1 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.30 // indirect
	github.com/aws/aws-sdk-go-v2/feature/s3/manager v1.23.38 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/accessanalyzer v1.58.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/account v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/accountaccess v1.7.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/acm v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/acmpca v1.59.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol v1.13.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/amp v1.56.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/amplify v1.50.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/apigateway v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/apigatewayv2 v1.47.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/appconfig v1.55.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/appfabric v1.30.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/appflow v1.62.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/appintegrations v1.54.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/applicationautoscaling v1.52.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/applicationinsights v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/applicationsignals v1.35.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/appmesh v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/apprunner v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/appstream v1.77.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/appsync v1.63.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/arcregionswitch v1.24.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/arczonalshift v1.35.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/athena v1.71.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/auditmanager v1.56.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/autoscaling v1.83.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/autoscalingplans v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/backup v1.73.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/batch v1.80.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/bcmdataexports v1.26.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrock v1.76.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockagent v1.72.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol v1.87.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockdataautomation v1.26.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.65.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/billing v1.25.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/budgets v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chatbot v1.25.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chime v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chimesdkvoice v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cleanrooms v1.62.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloud9 v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudcontrol v1.39.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudformation v1.88.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudfront v1.79.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudfrontkeyvaluestore v1.24.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudhsmv2 v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudsearch v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudtrail v1.66.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudwatch v1.78.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs v1.93.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudwatchomni v1.7.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codeartifact v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codebuild v1.80.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codecatalyst v1.31.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codecommit v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codeconnections v1.23.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codedeploy v1.48.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/codeguruprofiler v1.39.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codegurureviewer v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codepipeline v1.58.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codestarconnections v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codestarnotifications v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cognitoidentity v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider v1.81.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/comprehend v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/computeoptimizer v1.64.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/configservice v1.77.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/connect v1.222.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/connectcases v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/controltower v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/costandusagereportservice v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/costexplorer v1.77.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/costoptimizationhub v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/customerprofiles v1.78.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/databasemigrationservice v1.76.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/databrew v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/dataexchange v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/datapipeline v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/datasync v1.71.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/datazone v1.86.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/dax v1.39.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/detective v1.48.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/devicefarm v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/devopsagent v1.27.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/devopsguru v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/directconnect v1.57.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/directoryservice v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/directoryservicedata v1.18.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/dlm v1.47.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/docdb v1.60.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/docdbelastic v1.31.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/drs v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/dsql v1.25.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.75.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ec2 v1.354.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecr v1.71.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecrpublic v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecs v1.107.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/efs v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticache v1.67.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticbeanstalk v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticloadbalancing v1.43.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 v1.67.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticsearchservice v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/elastictranscoder v1.33.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/emr v1.73.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/emrcontainers v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/emrserverless v1.54.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/eventbridge v1.56.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/eventbridgev2 v1.2.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/evidently v1.30.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/evs v1.27.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/finspace v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/firehose v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/fis v1.47.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/fms v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/fsx v1.77.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/gamelift v1.70.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/glacier v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/globalaccelerator v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/glue v1.179.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/grafana v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/greengrass v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/groundstation v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/guardduty v1.103.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/healthlake v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/iam v1.71.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/identitystore v1.51.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/imagebuilder v1.71.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/inspector v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/inspector2 v1.67.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/interconnect v1.11.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.17 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internetmonitor v1.36.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/invoicing v1.27.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/iot v1.85.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ivs v1.64.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ivschat v1.32.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kafka v1.67.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kafkaconnect v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kendra v1.70.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/keyspaces v1.38.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kinesis v1.59.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/kinesisanalytics v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kinesisanalyticsv2 v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kinesisvideo v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kms v1.64.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/lakeformation v1.61.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/lambda v1.120.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/lambdacore v1.15.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/lambdamicrovms v1.14.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/lambdaweb v1.3.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/launchwizard v1.25.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/lexmodelbuildingservice v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/lexmodelsv2 v1.73.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/licensemanager v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/lightsail v1.73.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/location v1.61.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/m2 v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/macie2 v1.61.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mailmanager v1.28.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediaconnect v1.65.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediaconvert v1.110.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/medialive v1.120.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediapackage v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediapackagev2 v1.54.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediapackagevod v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediastore v1.39.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/memorydb v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mgn v1.60.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mpa v1.17.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mq v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mwaa v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mwaaserverless v1.17.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/neptune v1.56.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/neptunegraph v1.33.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/networkfirewall v1.83.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/networkflowmonitor v1.22.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/networkmanager v1.56.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/networkmonitor v1.23.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/networksecuritymanager v1.2.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/notifications v1.18.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/notificationscontacts v1.15.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/oam v1.33.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/observabilityadmin v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/odb v1.30.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/opensearch v1.91.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/opensearchserverless v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/organizations v1.65.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/osis v1.31.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/outposts v1.75.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/paymentcryptography v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pcaconnectorad v1.26.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pcs v1.37.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pinpoint v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pinpointsmsvoicev2 v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pipes v1.33.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/polly v1.70.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pricing v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pricingplanmanager v1.6.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/qbusiness v1.44.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/qldb v1.32.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/quicksight v1.143.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ram v1.47.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rbin v1.37.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rds v1.137.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rdsdata v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/redshift v1.74.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/redshiftdata v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/redshiftserverless v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rekognition v1.63.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/resiliencehub v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/resiliencehubv2 v1.16.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/resourceexplorer2 v1.34.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/resourcegroups v1.43.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi v1.43.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rolesanywhere v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53 v1.74.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53domains v1.48.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53profiles v1.20.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53resolver v1.56.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rum v1.41.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3 v1.118.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3control v1.83.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3files v1.12.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3outposts v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3tables v1.30.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3vectors v1.20.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sagemaker v1.297.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/savingsplans v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/scheduler v1.28.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/schemas v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.52.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/securityhub v1.89.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/securityir v1.21.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/securitylake v1.35.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/serverlessapplicationrepository v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/servicecatalog v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/servicecatalogappregistry v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/servicediscovery v1.51.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/servicequotas v1.44.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ses v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sesv2 v1.81.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sfn v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/shield v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/signer v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.15.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sns v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sqs v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssm v1.85.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssmcontacts v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssmincidents v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssmquicksetup v1.18.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssmsap v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssoadmin v1.54.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/storagegateway v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/swf v1.45.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/synthetics v1.54.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/taxsettings v1.31.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb v1.34.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/timestreamquery v1.47.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/timestreamwrite v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/transcribe v1.69.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/transfer v1.87.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/uxc v1.10.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/verifiedpermissions v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/vpclattice v1.35.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/waf v1.41.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/wafregional v1.41.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/wafv2 v1.90.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/wellarchitected v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/workmail v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/workspaces v1.89.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/workspacesweb v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/xray v1.47.1 // indirect
	github.com/beevik/etree v1.8.1 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/blang/semver/v4 v4.0.0 // indirect
	github.com/cedar-policy/cedar-go v1.8.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cloudflare/circl v1.6.5 // indirect
	github.com/dave/jennifer v1.7.1 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/emicklei/go-restful/v3 v3.13.0 // indirect
	github.com/evanphx/json-patch v5.9.11+incompatible // indirect
	github.com/evanphx/json-patch/v5 v5.9.11 // indirect
	github.com/fatih/camelcase v1.0.0 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/fxamacker/cbor/v2 v2.9.1 // indirect
	github.com/gertd/go-pluralize v0.2.1 // indirect
	github.com/getkin/kin-openapi v0.149.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-logr/zapr v1.3.0 // indirect
	github.com/go-openapi/jsonpointer v1.0.0 // indirect
	github.com/go-openapi/jsonreference v1.0.0 // indirect
	github.com/go-openapi/swag v0.27.1 // indirect
	github.com/go-openapi/swag/cmdutils v0.27.1 // indirect
	github.com/go-openapi/swag/conv v0.27.1 // indirect
	github.com/go-openapi/swag/fileutils v0.27.1 // indirect
	github.com/go-openapi/swag/jsonutils v0.27.1 // indirect
	github.com/go-openapi/swag/loading v0.27.1 // indirect
	github.com/go-openapi/swag/mangling v0.27.1 // indirect
	github.com/go-openapi/swag/netutils v0.27.1 // indirect
	github.com/go-openapi/swag/pools v0.27.1 // indirect
	github.com/go-openapi/swag/stringutils v0.27.1 // indirect
	github.com/go-openapi/swag/typeutils v0.27.1 // indirect
	github.com/go-openapi/swag/yamlutils v0.27.1 // indirect
	github.com/gobuffalo/flect v1.0.3 // indirect
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/golang/groupcache v0.0.0-20241129210726-2c02b8208cf8 // indirect
	github.com/golang/mock v1.6.0 // indirect
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/google/gnostic-models v0.7.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/aws-cloudformation-resource-schema-sdk-go v0.24.0 // indirect
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-checkpoint v0.5.0 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-cty v1.5.0 // indirect
	github.com/hashicorp/go-hclog v1.6.3 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/hashicorp/go-plugin v1.8.0 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.8 // indirect
	github.com/hashicorp/go-set/v3 v3.0.1 // indirect
	github.com/hashicorp/go-uuid v1.0.4 // indirect
	github.com/hashicorp/go-version v1.9.0 // indirect
	github.com/hashicorp/hc-install v0.9.5 // indirect
	github.com/hashicorp/hcl/v2 v2.25.0 // indirect
	github.com/hashicorp/logutils v1.0.0 // indirect
	github.com/hashicorp/terraform-exec v0.25.3 // indirect
	github.com/hashicorp/terraform-plugin-framework-jsontypes v0.2.0 // indirect
	github.com/hashicorp/terraform-plugin-framework-timeouts v0.7.0 // indirect
	github.com/hashicorp/terraform-plugin-framework-timetypes v0.5.0 // indirect
	github.com/hashicorp/terraform-plugin-framework-validators v0.19.0 // indirect
	github.com/hashicorp/terraform-plugin-log v0.11.0 // indirect
	github.com/hashicorp/terraform-plugin-testing v1.16.0 // indirect
	github.com/hashicorp/terraform-registry-address v0.5.0 // indirect
	github.com/hashicorp/terraform-svchost v0.2.1 // indirect
	github.com/hashicorp/yamux v0.1.2 // indirect
	github.com/iancoleman/strcase v0.3.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jmespath/go-jmespath v0.4.0 // indirect
	github.com/mattbaird/jsonpatch v0.0.0-20240118010651-0ba75a80ca38 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/go-homedir v1.1.0 // indirect
	github.com/mitchellh/go-ps v1.0.0 // indirect
	github.com/mitchellh/go-testing-interface v1.14.1 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.3-0.20250322232337-35a7c28c31ee // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/muvaf/typewriter v0.0.0-20240614220100-70f9d4a54ea0 // indirect
	github.com/oasdiff/oasdiff v1.26.1 // indirect
	github.com/oasdiff/yaml v0.1.1 // indirect
	github.com/oasdiff/yaml3 v0.0.14 // indirect
	github.com/oklog/run v1.2.0 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.72.0 // indirect
	github.com/prometheus/procfs v0.22.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/shopspring/decimal v1.5.0 // indirect
	github.com/smartystreets/goconvey v1.8.1 // indirect
	github.com/spf13/afero v1.15.0 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	github.com/tidwall/gjson v1.18.0 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.2.1 // indirect
	github.com/tidwall/sjson v1.2.5 // indirect
	github.com/tmccombs/hcl2json v0.3.3 // indirect
	github.com/upbound/uptest v0.12.1-0.20260728095952-c230a8044006 // indirect
	github.com/vmihailenco/msgpack v4.0.4+incompatible // indirect
	github.com/vmihailenco/msgpack/v5 v5.4.1 // indirect
	github.com/vmihailenco/tagparser/v2 v2.0.0 // indirect
	github.com/wI2L/jsondiff v0.7.1 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	github.com/xeipuuv/gojsonpointer v0.0.0-20190905194746-02993c407bfb // indirect
	github.com/xeipuuv/gojsonreference v0.0.0-20180127040603-bd5ef7bd5415 // indirect
	github.com/xeipuuv/gojsonschema v1.2.0 // indirect
	github.com/xhit/go-str2duration/v2 v2.1.0 // indirect
	github.com/yargevad/filepathx v1.0.0 // indirect
	github.com/yuin/goldmark v1.8.4 // indirect
	github.com/zclconf/go-cty v1.19.0 // indirect
	github.com/zclconf/go-cty-yaml v1.0.3 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws v0.71.0 // indirect
	go.opentelemetry.io/otel v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.28.0 // indirect
	go.yaml.in/yaml/v2 v2.4.4 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	go.yaml.in/yaml/v4 v4.0.0-rc.6 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba // indirect
	golang.org/x/mod v0.42.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/oauth2 v0.37.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/telemetry v0.0.0-20261009151841-97e8ea77aa2a // indirect
	golang.org/x/term v0.48.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.52.0 // indirect
	gomodules.xyz/jsonpatch/v2 v2.5.0 // indirect
	google.golang.org/appengine v1.6.8 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/dnaeon/go-vcr.v4 v4.0.7 // indirect
	gopkg.in/evanphx/json-patch.v4 v4.13.0 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	gopkg.in/ini.v1 v1.67.0 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
	k8s.io/code-generator v0.37.4 // indirect
	k8s.io/component-base v0.37.4 // indirect
	k8s.io/gengo/v2 v2.0.0-20260408192533-25e2208e0dc3 // indirect
	k8s.io/klog/v2 v2.140.0 // indirect
	k8s.io/kube-openapi v0.0.0-20260721132016-d427ff9ee9ad // indirect
	sigs.k8s.io/json v0.0.0-20250730193827-2d320260d730 // indirect
	sigs.k8s.io/structured-merge-diff/v6 v6.4.2 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)

replace github.com/hashicorp/terraform-provider-aws => github.com/upbound/terraform-provider-aws v0.0.0-20261216092808-582d6d5ef287

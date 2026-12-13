export interface Adopter {
  name: string;
  url: string;
  img: string;
  description: string;
}

export const adopters: Adopter[] = [
  // Big brand names (first three double as the "featured" showcase)
  {
    name: 'Microsoft',
    url: 'https://github.com/Azure/Azure-Sentinel',
    img: 'https://github.com/microsoft.png',
    description:
      'Azure Sentinel, Microsoft’s cloud-native SIEM used by enterprises worldwide, relies on Task to orchestrate its repository automation.'
  },
  {
    name: 'Anthropic',
    url: 'https://github.com/anthropics/buffa',
    img: 'https://github.com/anthropics.png',
    description:
      'Anthropic’s Rust protobuf implementation, buffa, uses Task for its build and release tooling.'
  },
  {
    name: 'Docker',
    url: 'https://github.com/docker/mcp-registry',
    img: 'https://github.com/docker.png',
    description:
      'The industry-standard container platform uses Task in mcp-registry, the official registry for Docker Model Context Protocol servers.'
  },
  // Other big brands
  {
    name: 'Google Cloud',
    url: 'https://github.com/GoogleCloudPlatform/deploystack',
    img: 'https://github.com/GoogleCloudPlatform.png',
    description:
      'DeployStack, Google Cloud’s one-click Terraform deployment tool, automates its workflows with Task.'
  },
  {
    name: 'AWS',
    url: 'https://github.com/aws-samples/appmod-blueprints',
    img: 'https://github.com/aws-samples.png',
    description:
      'The AWS Samples AppMod Blueprints reference platform uses Task to orchestrate its demo environments.'
  },
  {
    name: 'Canonical',
    url: 'https://github.com/canonical/ubuntu.com',
    img: 'https://github.com/canonical.png',
    description:
      'The nostalgic ubuntu.com website is built by Canonical with the help of Task.'
  },
  {
    name: 'Mozilla',
    url: 'https://github.com/mozilla/firefox-mcp',
    img: 'https://github.com/mozilla.png',
    description:
      'The Firefox MCP has build, format, test, CI and more automated by Task.'
  },
  {
    name: 'Charm',
    url: 'https://github.com/charmbracelet/crush',
    img: 'https://github.com/charmbracelet.png',
    description:
      'The team behind Bubble Tea, a TUI framework for Go, uses Task to build Crush, the glamorous coding agent for all.'
  },
  {
    name: 'Arduino CLI',
    url: 'https://github.com/arduino/arduino-cli',
    img: 'https://github.com/arduino.png',
    description:
      'The official Arduino command-line tool. Task powers the entire Arduino developer tooling stack across 70+ repositories.'
  },
  {
    name: 'MongoDB',
    url: 'https://github.com/mongodb/mongo-go-driver',
    img: 'https://github.com/mongodb.png',
    description:
      'The official Go driver for MongoDB uses Task to orchestrate its build, lint, formatting, and full test suite across every commit.'
  },
  {
    name: 'Redpanda',
    url: 'https://github.com/redpanda-data/connect',
    img: 'https://github.com/redpanda-data.png',
    description:
      'Redpanda Connect, the stream processor formerly known as Benthos, uses Task to orchestrate builds, Docker images, test suites, and its GitHub release pipeline.'
  },
  {
    name: 'HashiCorp',
    url: 'https://github.com/hashicorp/terraform-aws-terraform-enterprise-hvd',
    img: 'https://github.com/hashicorp.png',
    description:
      'HashiCorp ships Task across its Validated Design modules for Terraform, Vault, Consul, Nomad, and Boundary on AWS, Azure, and GCP.'
  },
  // Notable open source projects
  {
    name: 'GoReleaser',
    url: 'https://github.com/goreleaser/goreleaser',
    img: 'https://github.com/goreleaser.png',
    description:
      'Release engineering, simplified. GoReleaser is the de-facto release automation tool for Go projects.'
  },
  {
    name: 'Tyk',
    url: 'https://github.com/TykTechnologies/tyk',
    img: 'https://github.com/TykTechnologies.png',
    description:
      'Open source API gateway supporting REST, GraphQL, TCP and gRPC, automated end-to-end with Task.'
  },
  {
    name: 'FerretDB',
    url: 'https://github.com/FerretDB/FerretDB',
    img: 'https://github.com/FerretDB.png',
    description:
      'A truly open-source MongoDB alternative built on PostgreSQL, with Task driving every build and release step.'
  },
  {
    name: 'Flet',
    url: 'https://github.com/flet-dev/flet',
    img: 'https://github.com/flet-dev.png',
    description:
      'Build realtime web, mobile and desktop apps in Python, with no frontend experience required.'
  },
  {
    name: 'Outline',
    url: 'https://github.com/OutlineFoundation/outline-server',
    img: 'https://github.com/OutlineFoundation.png',
    description:
      'Outline, the open-source proxy server originally built by Jigsaw (Google), uses Task for its build pipeline.'
  },
  {
    name: 'werf',
    url: 'https://github.com/werf/werf',
    img: 'https://github.com/werf.png',
    description:
      'werf, the CNCF-hosted CI/CD tool for shipping software to Kubernetes, uses Task as its build and development entry point.'
  },
  {
    name: 'Gobuster',
    url: 'https://github.com/OJ/gobuster',
    img: 'https://github.com/OJ.png',
    description:
      'The ubiquitous directory, DNS and virtual-host brute-forcing tool trusted by pen testers worldwide runs its entire build through Task.'
  }
  // NOTE(@andreynering): Vercel migrated away from Task to Mise in this reposiroty
  // {
  //   name: 'Vercel',
  //   url: 'https://github.com/vercel/terraform-provider-vercel',
  //   img: 'https://github.com/vercel.png',
  //   description:
  //     'The team behind Next.js and the leading frontend cloud platform uses Task to run and release the official Vercel Terraform provider.'
  // }
];

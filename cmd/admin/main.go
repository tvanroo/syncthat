// syncthat-admin is the administration CLI for generating customer
// installers, managing swarm CAs, and issuing agent certificates.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "generate-customer":
		cmdGenerateCustomer(os.Args[2:])
	case "generate-ca":
		cmdGenerateCA(os.Args[2:])
	case "issue-cert":
		cmdIssueCert(os.Args[2:])
	case "version":
		fmt.Printf("syncthat-admin %s\n", version)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage: syncthat-admin <command> [options]

Commands:
  generate-customer  Generate customer-specific agent installers
  generate-ca        Generate a new swarm CA certificate
  issue-cert         Issue a new agent certificate
  version            Print version
`)
}

func cmdGenerateCustomer(args []string) {
	fs := flag.NewFlagSet("generate-customer", flag.ExitOnError)
	name := fs.String("name", "", "customer name (required)")
	agents := fs.Int("agents", 1, "number of agent installers to generate")
	mode := fs.String("mode", "standard", "security mode: standard or high-security")
	output := fs.String("output", "./output", "output directory for installers")
	rendezvousURL := fs.String("rendezvous-url", "", "rendezvous server URL (required)")
	fs.Parse(args)

	if *name == "" || *rendezvousURL == "" {
		fs.Usage()
		os.Exit(1)
	}

	log.Printf("generating %d agent installers for customer %q (mode=%s)", *agents, *name, *mode)

	// TODO: implement
	// 1. Generate or load Swarm CA
	//    - standard: generate locally, save to output dir
	//    - high-security: generate in AKV, save only cert (not key)
	// 2. For each agent:
	//    a. Issue agent cert signed by Swarm CA
	//    b. Generate agent config YAML with:
	//       - rendezvous_url, swarm_ca_cert, agent_cert, agent_key
	//    c. Package into installer (Linux .sh or Windows .exe)
	// 3. Save Swarm CA cert (and key for standard mode) to output dir

	_ = output
	log.Println("generate-customer not yet implemented")
}

func cmdGenerateCA(args []string) {
	fs := flag.NewFlagSet("generate-ca", flag.ExitOnError)
	name := fs.String("name", "", "CA common name (e.g. 'Acme Corp Swarm CA')")
	output := fs.String("output", "./", "output directory")
	fs.Parse(args)

	if *name == "" {
		fs.Usage()
		os.Exit(1)
	}

	// TODO: implement
	// - cert.GenerateSwarmCA(*name)
	// - cert.SavePEM(certPEM, keyPEM, certPath, keyPath)
	_ = output
	log.Printf("generate-ca for %q not yet implemented", *name)
}

func cmdIssueCert(args []string) {
	fs := flag.NewFlagSet("issue-cert", flag.ExitOnError)
	caKey := fs.String("ca-key", "", "path to CA private key PEM")
	caCert := fs.String("ca-cert", "", "path to CA certificate PEM")
	agentName := fs.String("agent-name", "", "agent name for the certificate")
	output := fs.String("output", "./", "output directory")
	fs.Parse(args)

	if *caKey == "" || *caCert == "" || *agentName == "" {
		fs.Usage()
		os.Exit(1)
	}

	// TODO: implement
	// - cert.LoadSwarmIdentity(*caCert, *caKey)
	// - cert.IssueAgentCert(identity.CACert, identity.CAKey, *agentName)
	// - cert.SavePEM(certPEM, keyPEM, ...)
	_ = output
	log.Printf("issue-cert for %q not yet implemented", *agentName)
}

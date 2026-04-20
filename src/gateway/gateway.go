package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/openpc/system/src/executor"
	"github.com/openpc/system/src/gene"
	"github.com/openpc/system/src/kernel"
	"github.com/openpc/system/src/pure"
)

// Request represents the incoming API call
type Request struct {
	ID      string `json:"id"`
	Command string `json:"command"`
}

// Response represents the physical system response
type Response struct {
	ID        string      `json:"id"`
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Duration  string      `json:"duration,omitempty"`
	Verified  bool        `json:"verified"`
}

// OpcGateway provides a REST API for the OpenPC System
type OpcGateway struct {
	Kernel    *kernel.OpcKernel
	Pipeline  *pure.PurePipeline
	Executor  *executor.OpcExecutor
	GeneStore *gene.GeneStore
	mu        sync.Mutex
}

func NewOpcGateway(port int) *OpcGateway {
	// Initialize Internal Components
	p := pure.NewPurePipeline()
	p.AddFilter(&pure.SyntaxFilter{})
	p.AddFilter(&pure.SemanticFilter{AllowedActions: []string{"EXEC", "PING", "STATUS"}})
	p.AddFilter(&pure.BoundaryFilter{Blacklist: []string{"/etc/passwd", "/root/.ssh"}})
	p.AddFilter(&pure.ContextFilter{DeviceFingerprint: "OPC-GATEWAY-API"})

	k := kernel.NewKernel(100, 1000)
	k.Start()

	ex := executor.NewOpcExecutor("/tmp/opc-sandbox")
	gs := gene.NewGeneStore("/root/downloads/opcsystem/genes.json")

	return &OpcGateway{
		Kernel:    k,
		Pipeline:  p,
		Executor:  ex,
		GeneStore: gs,
	}
}

func (g *OpcGateway) Serve(port int) {
	http.HandleFunc("/api/dispatch", g.handleDispatch)
	http.HandleFunc("/api/health", g.handleHealth)
	
	fmt.Printf("🌐 OpenPC Gateway listening on :%d\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		fmt.Printf("Fatal Gateway Error: %v\n", err)
	}
}

func (g *OpcGateway) handleDispatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		g.sendResponse(w, Response{Success: false, Error: "Invalid JSON request"})
		return
	}

	// --- THE PHYSICAL LOOP (API VERSION) ---

	// 1. Purification
	cleaned, err := g.Pipeline.Process(req.Command)
	if err != nil {
		g.sendResponse(w, Response{ID: req.ID, Success: false, Error: fmt.Sprintf("PureLayer Blocked: %v", err)})
		return
	}

	// 2. Gene Recall
	finalCmd := cleaned.(string)
	if replacement, found := g.GeneStore.Recall(finalCmd); found {
		finalCmd = replacement
	}

	// 3. Kernel Dispatch
	action := "UNKNOWN"
	if strings.Contains(strings.ToUpper(finalCmd), "PING") {
		action = "PING"
	} else if strings.Contains(strings.ToUpper(finalCmd), "EXEC") {
		action = "EXEC"
	} else if strings.Contains(strings.ToUpper(finalCmd), "STATUS") {
		action = "STATUS"
	}

	respChan := g.Kernel.Dispatch(req.ID, action, finalCmd)
	kResp := <-respChan

	// 4. Physical Execution (if EXEC)
	if action == "EXEC" {
		actualCmd := strings.TrimPrefix(finalCmd, "[OPC-GATEWAY-API] EXEC ")
		actualCmd = strings.TrimPrefix(actualCmd, "EXEC ")
		
		validator := func(res executor.ExecutionResult) bool {
			return res.ExitCode == 0
		}

		res, verified := g.Executor.VerifyAndLearn(actualCmd, validator)
		g.sendResponse(w, Response{
			ID:       req.ID,
			Success:  verified,
			Data:     res.Stdout,
			Duration: res.Duration.String(),
			Verified: verified,
		})
	} else {
		g.sendResponse(w, Response{
			ID:      req.ID,
			Success: kResp.Success,
			Data:    kResp.Data,
			Error:   fmt.Sprintf("%v", kResp.Error),
		})
	}
}

func (g *OpcGateway) handleHealth(w http.ResponseWriter, r *http.Request) {
	g.sendResponse(w, Response{Success: true, Data: "OpenPC System Healthy"})
}

func (g *OpcGateway) sendResponse(w http.ResponseWriter, resp Response) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

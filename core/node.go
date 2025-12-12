package core

import (
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"net"
	"net/http"
)

//master node instance

type MasterNode struct {
	api     *gin.Engine
	ln      net.Listener
	svr     *grpc.Server
	nodeSvr *NodeServiceGrpcServer
}

func (n *MasterNode) Init() (err error) {
	//grpc server listener at port 50050
	n.ln, err = net.Listen("tcp", ":50050")
	if err != nil {
		return err
	}

	//grpc server
	n.svr = grpc.NewServer()

	//grpc service
	n.nodeSvr = GetNodeServiceGrpcServer()

	RegisterNodeServiceServer(n.svr, n.nodeSvr)

	n.api = gin.Default()
	n.api.POST("/tasks", func(c *gin.Context) {
		var payload struct {
			Cmd string `json:"cmd"`
		}

		if err := c.ShouldBindJSON(&payload); err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}

		n.nodeSvr.CmdChannel <- payload.Cmd
		c.AbortWithStatus(http.StatusOK)
	})
	return nil
}

func (n *MasterNode) Start() {
	go n.svr.Serve(n.ln)

	_ = n.api.Run(":9090")

	n.svr.Stop()
}

var node *MasterNode

func GetMasterNode() *MasterNode {
	if node == nil {
		node = &MasterNode{}

		if err := node.Init(); err != nil {
			panic(err)
		}
	}

	return node
}

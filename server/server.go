package server

import (
	"coal-mine/domain"
	"coal-mine/mine"
	"encoding/json"
	"net/http"
	"strconv"
)

type Server struct {
	mine *mine.Mine
	mux  *http.ServeMux
}
type hireMinerRequest struct {
	Class domain.MinerClass `json:"class"`
}
type MinerPrices struct {
	SmallPrice  domain.Coal
	NormalPrice domain.Coal
	StrongPrice domain.Coal
}

func NewServer(mine *mine.Mine) *Server {
	s := &Server{
		mine: mine,
		mux:  http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}
func (s *Server) handleGetMinerPrices(w http.ResponseWriter, r *http.Request) {
	d := MinerPrices{
		SmallPrice:  mine.SmallHireCost,
		NormalPrice: mine.NormalHireCost,
		StrongPrice: mine.StrongHireCost,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(d)
}
func (s *Server) handleHireMiner(w http.ResponseWriter, r *http.Request) {
	var req hireMinerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := s.mine.HireMiner(req.Class); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
func (s *Server) handleGetActiveMiners(w http.ResponseWriter, r *http.Request) {
	miners := s.mine.GetMiners()
	var infos []domain.MinerInfo
	for _, v := range miners {
		infos = append(infos, v.Info())
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(infos)
}
func (s *Server) handleGetMinersByClass(w http.ResponseWriter, r *http.Request) {
	classStr := r.PathValue("class")
	classInt, err := strconv.Atoi(classStr)
	if err != nil {
		http.Error(w, "invalid class", http.StatusBadRequest)
		return
	}
	var infos []domain.MinerInfo
	miners := s.mine.GetMiners()
	for _, miner := range miners {
		if miner.Info().MinerClass == domain.MinerClass(classInt) {
			infos = append(infos, miner.Info())
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(infos)
}
func (s *Server) handleGetEquipment(w http.ResponseWriter, r *http.Request) {
	equipment := s.mine.GetEquipment()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(equipment)
}
func (s *Server) handleBuyEquipment(w http.ResponseWriter, r *http.Request) {
	equipmentStr := r.PathValue("type")
	equipmentInt, err := strconv.Atoi(equipmentStr)
	if err != nil {
		http.Error(w, "invalid type", http.StatusBadRequest)
		return
	}
	if err := s.mine.BuyEquipment(domain.EquipmentType(equipmentInt)); err != nil {
		http.Error(w, "invalid purchase", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}
func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	stats := s.mine.GetStats()
	json.NewEncoder(w).Encode(stats)
}
func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	s.mine.Stop()
}
func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /miners", s.handleGetMinerPrices)
	s.mux.HandleFunc("POST /miners", s.handleHireMiner)
	s.mux.HandleFunc("GET /miners/active", s.handleGetActiveMiners)
	s.mux.HandleFunc("GET /miners/active/{class}", s.handleGetMinersByClass)
	s.mux.HandleFunc("GET /equipment", s.handleGetEquipment)
	s.mux.HandleFunc("POST /equipment/{type}", s.handleBuyEquipment)
	s.mux.HandleFunc("GET /mine/stats", s.handleGetStats)
	s.mux.HandleFunc("POST /mine/stop", s.handleStop)
}

func (s *Server) Run(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}

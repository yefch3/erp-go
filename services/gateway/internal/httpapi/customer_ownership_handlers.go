package httpapi

import (
	mdv1 "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"net/http"
)

func (s *Server) lookupCustomerName(w http.ResponseWriter, r *http.Request) {
	req := new(mdv1.LookupCustomerNameRequest)
	req.Name = r.URL.Query().Get("name")
	resp, err := s.Customers.LookupCustomerName(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) applyCustomerOwnership(w http.ResponseWriter, r *http.Request) {
	req := new(mdv1.ApplyCustomerOwnershipRequest)
	if !s.decodeBody(w, r, req) {
		return
	}
	resp, err := s.Customers.ApplyCustomerOwnership(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp.GetItem())
}

func (s *Server) listCustomerOwnership(w http.ResponseWriter, r *http.Request) {
	req := new(mdv1.ListCustomerOwnershipRequestsRequest)
	req.Review = boolFromQuery(r, "review")
	resp, err := s.Customers.ListCustomerOwnershipRequests(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) decideCustomerOwnership(w http.ResponseWriter, r *http.Request) {
	req := new(mdv1.DecideCustomerOwnershipRequest)
	if !s.decodeBody(w, r, req) {
		return
	}
	resp, err := s.Customers.DecideCustomerOwnership(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp.GetItem())
}

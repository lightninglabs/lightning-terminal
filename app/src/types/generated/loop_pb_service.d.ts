// package: looprpc
// file: loop.proto

import * as loop_pb from "./loop_pb";
import {grpc} from "@improbable-eng/grpc-web";

type SwapClientLoopOut = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.LoopOutRequest;
  readonly responseType: typeof loop_pb.SwapResponse;
};

type SwapClientLoopIn = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.LoopInRequest;
  readonly responseType: typeof loop_pb.SwapResponse;
};

type SwapClientMonitor = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: true;
  readonly requestType: typeof loop_pb.MonitorRequest;
  readonly responseType: typeof loop_pb.SwapStatus;
};

type SwapClientListSwaps = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListSwapsRequest;
  readonly responseType: typeof loop_pb.ListSwapsResponse;
};

type SwapClientSweepHtlc = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.SweepHtlcRequest;
  readonly responseType: typeof loop_pb.SweepHtlcResponse;
};

type SwapClientSwapInfo = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.SwapInfoRequest;
  readonly responseType: typeof loop_pb.SwapStatus;
};

type SwapClientAbandonSwap = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.AbandonSwapRequest;
  readonly responseType: typeof loop_pb.AbandonSwapResponse;
};

type SwapClientLoopOutTerms = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.TermsRequest;
  readonly responseType: typeof loop_pb.OutTermsResponse;
};

type SwapClientLoopOutQuote = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.QuoteRequest;
  readonly responseType: typeof loop_pb.OutQuoteResponse;
};

type SwapClientGetLoopInTerms = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.TermsRequest;
  readonly responseType: typeof loop_pb.InTermsResponse;
};

type SwapClientGetLoopInQuote = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.QuoteRequest;
  readonly responseType: typeof loop_pb.InQuoteResponse;
};

type SwapClientProbe = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ProbeRequest;
  readonly responseType: typeof loop_pb.ProbeResponse;
};

type SwapClientGetL402Tokens = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.TokensRequest;
  readonly responseType: typeof loop_pb.TokensResponse;
};

type SwapClientGetLsatTokens = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.TokensRequest;
  readonly responseType: typeof loop_pb.TokensResponse;
};

type SwapClientFetchL402Token = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.FetchL402TokenRequest;
  readonly responseType: typeof loop_pb.FetchL402TokenResponse;
};

type SwapClientGetInfo = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.GetInfoRequest;
  readonly responseType: typeof loop_pb.GetInfoResponse;
};

type SwapClientStopDaemon = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.StopDaemonRequest;
  readonly responseType: typeof loop_pb.StopDaemonResponse;
};

type SwapClientGetLiquidityParams = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.GetLiquidityParamsRequest;
  readonly responseType: typeof loop_pb.LiquidityParameters;
};

type SwapClientSetLiquidityParams = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.SetLiquidityParamsRequest;
  readonly responseType: typeof loop_pb.SetLiquidityParamsResponse;
};

type SwapClientSuggestSwaps = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.SuggestSwapsRequest;
  readonly responseType: typeof loop_pb.SuggestSwapsResponse;
};

type SwapClientListReservations = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListReservationsRequest;
  readonly responseType: typeof loop_pb.ListReservationsResponse;
};

type SwapClientInstantOut = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.InstantOutRequest;
  readonly responseType: typeof loop_pb.InstantOutResponse;
};

type SwapClientInstantOutQuote = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.InstantOutQuoteRequest;
  readonly responseType: typeof loop_pb.InstantOutQuoteResponse;
};

type SwapClientListInstantOuts = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListInstantOutsRequest;
  readonly responseType: typeof loop_pb.ListInstantOutsResponse;
};

type SwapClientNewStaticAddress = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.NewStaticAddressRequest;
  readonly responseType: typeof loop_pb.NewStaticAddressResponse;
};

type SwapClientUpdateStaticAddressLabel = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.UpdateStaticAddressLabelRequest;
  readonly responseType: typeof loop_pb.UpdateStaticAddressLabelResponse;
};

type SwapClientListUnspentDeposits = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListUnspentDepositsRequest;
  readonly responseType: typeof loop_pb.ListUnspentDepositsResponse;
};

type SwapClientWithdrawDeposits = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.WithdrawDepositsRequest;
  readonly responseType: typeof loop_pb.WithdrawDepositsResponse;
};

type SwapClientListStaticAddressDeposits = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListStaticAddressDepositsRequest;
  readonly responseType: typeof loop_pb.ListStaticAddressDepositsResponse;
};

type SwapClientListStaticAddressWithdrawals = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListStaticAddressWithdrawalRequest;
  readonly responseType: typeof loop_pb.ListStaticAddressWithdrawalResponse;
};

type SwapClientListStaticAddressSwaps = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListStaticAddressSwapsRequest;
  readonly responseType: typeof loop_pb.ListStaticAddressSwapsResponse;
};

type SwapClientGetStaticAddressSummary = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.StaticAddressSummaryRequest;
  readonly responseType: typeof loop_pb.StaticAddressSummaryResponse;
};

type SwapClientStaticAddressLoopIn = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.StaticAddressLoopInRequest;
  readonly responseType: typeof loop_pb.StaticAddressLoopInResponse;
};

type SwapClientStaticOpenChannel = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.StaticOpenChannelRequest;
  readonly responseType: typeof loop_pb.StaticOpenChannelResponse;
};

type SwapClientListStaticAddresses = {
  readonly methodName: string;
  readonly service: typeof SwapClient;
  readonly requestStream: false;
  readonly responseStream: false;
  readonly requestType: typeof loop_pb.ListStaticAddressesRequest;
  readonly responseType: typeof loop_pb.ListStaticAddressesResponse;
};

export class SwapClient {
  static readonly serviceName: string;
  static readonly LoopOut: SwapClientLoopOut;
  static readonly LoopIn: SwapClientLoopIn;
  static readonly Monitor: SwapClientMonitor;
  static readonly ListSwaps: SwapClientListSwaps;
  static readonly SweepHtlc: SwapClientSweepHtlc;
  static readonly SwapInfo: SwapClientSwapInfo;
  static readonly AbandonSwap: SwapClientAbandonSwap;
  static readonly LoopOutTerms: SwapClientLoopOutTerms;
  static readonly LoopOutQuote: SwapClientLoopOutQuote;
  static readonly GetLoopInTerms: SwapClientGetLoopInTerms;
  static readonly GetLoopInQuote: SwapClientGetLoopInQuote;
  static readonly Probe: SwapClientProbe;
  static readonly GetL402Tokens: SwapClientGetL402Tokens;
  static readonly GetLsatTokens: SwapClientGetLsatTokens;
  static readonly FetchL402Token: SwapClientFetchL402Token;
  static readonly GetInfo: SwapClientGetInfo;
  static readonly StopDaemon: SwapClientStopDaemon;
  static readonly GetLiquidityParams: SwapClientGetLiquidityParams;
  static readonly SetLiquidityParams: SwapClientSetLiquidityParams;
  static readonly SuggestSwaps: SwapClientSuggestSwaps;
  static readonly ListReservations: SwapClientListReservations;
  static readonly InstantOut: SwapClientInstantOut;
  static readonly InstantOutQuote: SwapClientInstantOutQuote;
  static readonly ListInstantOuts: SwapClientListInstantOuts;
  static readonly NewStaticAddress: SwapClientNewStaticAddress;
  static readonly UpdateStaticAddressLabel: SwapClientUpdateStaticAddressLabel;
  static readonly ListUnspentDeposits: SwapClientListUnspentDeposits;
  static readonly WithdrawDeposits: SwapClientWithdrawDeposits;
  static readonly ListStaticAddressDeposits: SwapClientListStaticAddressDeposits;
  static readonly ListStaticAddressWithdrawals: SwapClientListStaticAddressWithdrawals;
  static readonly ListStaticAddressSwaps: SwapClientListStaticAddressSwaps;
  static readonly GetStaticAddressSummary: SwapClientGetStaticAddressSummary;
  static readonly StaticAddressLoopIn: SwapClientStaticAddressLoopIn;
  static readonly StaticOpenChannel: SwapClientStaticOpenChannel;
  static readonly ListStaticAddresses: SwapClientListStaticAddresses;
}

export type ServiceError = { message: string, code: number; metadata: grpc.Metadata }
export type Status = { details: string, code: number; metadata: grpc.Metadata }

interface UnaryResponse {
  cancel(): void;
}
interface ResponseStream<T> {
  cancel(): void;
  on(type: 'data', handler: (message: T) => void): ResponseStream<T>;
  on(type: 'end', handler: (status?: Status) => void): ResponseStream<T>;
  on(type: 'status', handler: (status: Status) => void): ResponseStream<T>;
}
interface RequestStream<T> {
  write(message: T): RequestStream<T>;
  end(): void;
  cancel(): void;
  on(type: 'end', handler: (status?: Status) => void): RequestStream<T>;
  on(type: 'status', handler: (status: Status) => void): RequestStream<T>;
}
interface BidirectionalStream<ReqT, ResT> {
  write(message: ReqT): BidirectionalStream<ReqT, ResT>;
  end(): void;
  cancel(): void;
  on(type: 'data', handler: (message: ResT) => void): BidirectionalStream<ReqT, ResT>;
  on(type: 'end', handler: (status?: Status) => void): BidirectionalStream<ReqT, ResT>;
  on(type: 'status', handler: (status: Status) => void): BidirectionalStream<ReqT, ResT>;
}

export class SwapClientClient {
  readonly serviceHost: string;

  constructor(serviceHost: string, options?: grpc.RpcOptions);
  loopOut(
    requestMessage: loop_pb.LoopOutRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SwapResponse|null) => void
  ): UnaryResponse;
  loopOut(
    requestMessage: loop_pb.LoopOutRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SwapResponse|null) => void
  ): UnaryResponse;
  loopIn(
    requestMessage: loop_pb.LoopInRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SwapResponse|null) => void
  ): UnaryResponse;
  loopIn(
    requestMessage: loop_pb.LoopInRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SwapResponse|null) => void
  ): UnaryResponse;
  monitor(requestMessage: loop_pb.MonitorRequest, metadata?: grpc.Metadata): ResponseStream<loop_pb.SwapStatus>;
  listSwaps(
    requestMessage: loop_pb.ListSwapsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListSwapsResponse|null) => void
  ): UnaryResponse;
  listSwaps(
    requestMessage: loop_pb.ListSwapsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListSwapsResponse|null) => void
  ): UnaryResponse;
  sweepHtlc(
    requestMessage: loop_pb.SweepHtlcRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SweepHtlcResponse|null) => void
  ): UnaryResponse;
  sweepHtlc(
    requestMessage: loop_pb.SweepHtlcRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SweepHtlcResponse|null) => void
  ): UnaryResponse;
  swapInfo(
    requestMessage: loop_pb.SwapInfoRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SwapStatus|null) => void
  ): UnaryResponse;
  swapInfo(
    requestMessage: loop_pb.SwapInfoRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SwapStatus|null) => void
  ): UnaryResponse;
  abandonSwap(
    requestMessage: loop_pb.AbandonSwapRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.AbandonSwapResponse|null) => void
  ): UnaryResponse;
  abandonSwap(
    requestMessage: loop_pb.AbandonSwapRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.AbandonSwapResponse|null) => void
  ): UnaryResponse;
  loopOutTerms(
    requestMessage: loop_pb.TermsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.OutTermsResponse|null) => void
  ): UnaryResponse;
  loopOutTerms(
    requestMessage: loop_pb.TermsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.OutTermsResponse|null) => void
  ): UnaryResponse;
  loopOutQuote(
    requestMessage: loop_pb.QuoteRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.OutQuoteResponse|null) => void
  ): UnaryResponse;
  loopOutQuote(
    requestMessage: loop_pb.QuoteRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.OutQuoteResponse|null) => void
  ): UnaryResponse;
  getLoopInTerms(
    requestMessage: loop_pb.TermsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InTermsResponse|null) => void
  ): UnaryResponse;
  getLoopInTerms(
    requestMessage: loop_pb.TermsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InTermsResponse|null) => void
  ): UnaryResponse;
  getLoopInQuote(
    requestMessage: loop_pb.QuoteRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InQuoteResponse|null) => void
  ): UnaryResponse;
  getLoopInQuote(
    requestMessage: loop_pb.QuoteRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InQuoteResponse|null) => void
  ): UnaryResponse;
  probe(
    requestMessage: loop_pb.ProbeRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ProbeResponse|null) => void
  ): UnaryResponse;
  probe(
    requestMessage: loop_pb.ProbeRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ProbeResponse|null) => void
  ): UnaryResponse;
  getL402Tokens(
    requestMessage: loop_pb.TokensRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.TokensResponse|null) => void
  ): UnaryResponse;
  getL402Tokens(
    requestMessage: loop_pb.TokensRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.TokensResponse|null) => void
  ): UnaryResponse;
  getLsatTokens(
    requestMessage: loop_pb.TokensRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.TokensResponse|null) => void
  ): UnaryResponse;
  getLsatTokens(
    requestMessage: loop_pb.TokensRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.TokensResponse|null) => void
  ): UnaryResponse;
  fetchL402Token(
    requestMessage: loop_pb.FetchL402TokenRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.FetchL402TokenResponse|null) => void
  ): UnaryResponse;
  fetchL402Token(
    requestMessage: loop_pb.FetchL402TokenRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.FetchL402TokenResponse|null) => void
  ): UnaryResponse;
  getInfo(
    requestMessage: loop_pb.GetInfoRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.GetInfoResponse|null) => void
  ): UnaryResponse;
  getInfo(
    requestMessage: loop_pb.GetInfoRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.GetInfoResponse|null) => void
  ): UnaryResponse;
  stopDaemon(
    requestMessage: loop_pb.StopDaemonRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StopDaemonResponse|null) => void
  ): UnaryResponse;
  stopDaemon(
    requestMessage: loop_pb.StopDaemonRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StopDaemonResponse|null) => void
  ): UnaryResponse;
  getLiquidityParams(
    requestMessage: loop_pb.GetLiquidityParamsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.LiquidityParameters|null) => void
  ): UnaryResponse;
  getLiquidityParams(
    requestMessage: loop_pb.GetLiquidityParamsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.LiquidityParameters|null) => void
  ): UnaryResponse;
  setLiquidityParams(
    requestMessage: loop_pb.SetLiquidityParamsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SetLiquidityParamsResponse|null) => void
  ): UnaryResponse;
  setLiquidityParams(
    requestMessage: loop_pb.SetLiquidityParamsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SetLiquidityParamsResponse|null) => void
  ): UnaryResponse;
  suggestSwaps(
    requestMessage: loop_pb.SuggestSwapsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SuggestSwapsResponse|null) => void
  ): UnaryResponse;
  suggestSwaps(
    requestMessage: loop_pb.SuggestSwapsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.SuggestSwapsResponse|null) => void
  ): UnaryResponse;
  listReservations(
    requestMessage: loop_pb.ListReservationsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListReservationsResponse|null) => void
  ): UnaryResponse;
  listReservations(
    requestMessage: loop_pb.ListReservationsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListReservationsResponse|null) => void
  ): UnaryResponse;
  instantOut(
    requestMessage: loop_pb.InstantOutRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InstantOutResponse|null) => void
  ): UnaryResponse;
  instantOut(
    requestMessage: loop_pb.InstantOutRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InstantOutResponse|null) => void
  ): UnaryResponse;
  instantOutQuote(
    requestMessage: loop_pb.InstantOutQuoteRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InstantOutQuoteResponse|null) => void
  ): UnaryResponse;
  instantOutQuote(
    requestMessage: loop_pb.InstantOutQuoteRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.InstantOutQuoteResponse|null) => void
  ): UnaryResponse;
  listInstantOuts(
    requestMessage: loop_pb.ListInstantOutsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListInstantOutsResponse|null) => void
  ): UnaryResponse;
  listInstantOuts(
    requestMessage: loop_pb.ListInstantOutsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListInstantOutsResponse|null) => void
  ): UnaryResponse;
  newStaticAddress(
    requestMessage: loop_pb.NewStaticAddressRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.NewStaticAddressResponse|null) => void
  ): UnaryResponse;
  newStaticAddress(
    requestMessage: loop_pb.NewStaticAddressRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.NewStaticAddressResponse|null) => void
  ): UnaryResponse;
  updateStaticAddressLabel(
    requestMessage: loop_pb.UpdateStaticAddressLabelRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.UpdateStaticAddressLabelResponse|null) => void
  ): UnaryResponse;
  updateStaticAddressLabel(
    requestMessage: loop_pb.UpdateStaticAddressLabelRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.UpdateStaticAddressLabelResponse|null) => void
  ): UnaryResponse;
  listUnspentDeposits(
    requestMessage: loop_pb.ListUnspentDepositsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListUnspentDepositsResponse|null) => void
  ): UnaryResponse;
  listUnspentDeposits(
    requestMessage: loop_pb.ListUnspentDepositsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListUnspentDepositsResponse|null) => void
  ): UnaryResponse;
  withdrawDeposits(
    requestMessage: loop_pb.WithdrawDepositsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.WithdrawDepositsResponse|null) => void
  ): UnaryResponse;
  withdrawDeposits(
    requestMessage: loop_pb.WithdrawDepositsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.WithdrawDepositsResponse|null) => void
  ): UnaryResponse;
  listStaticAddressDeposits(
    requestMessage: loop_pb.ListStaticAddressDepositsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressDepositsResponse|null) => void
  ): UnaryResponse;
  listStaticAddressDeposits(
    requestMessage: loop_pb.ListStaticAddressDepositsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressDepositsResponse|null) => void
  ): UnaryResponse;
  listStaticAddressWithdrawals(
    requestMessage: loop_pb.ListStaticAddressWithdrawalRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressWithdrawalResponse|null) => void
  ): UnaryResponse;
  listStaticAddressWithdrawals(
    requestMessage: loop_pb.ListStaticAddressWithdrawalRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressWithdrawalResponse|null) => void
  ): UnaryResponse;
  listStaticAddressSwaps(
    requestMessage: loop_pb.ListStaticAddressSwapsRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressSwapsResponse|null) => void
  ): UnaryResponse;
  listStaticAddressSwaps(
    requestMessage: loop_pb.ListStaticAddressSwapsRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressSwapsResponse|null) => void
  ): UnaryResponse;
  getStaticAddressSummary(
    requestMessage: loop_pb.StaticAddressSummaryRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StaticAddressSummaryResponse|null) => void
  ): UnaryResponse;
  getStaticAddressSummary(
    requestMessage: loop_pb.StaticAddressSummaryRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StaticAddressSummaryResponse|null) => void
  ): UnaryResponse;
  staticAddressLoopIn(
    requestMessage: loop_pb.StaticAddressLoopInRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StaticAddressLoopInResponse|null) => void
  ): UnaryResponse;
  staticAddressLoopIn(
    requestMessage: loop_pb.StaticAddressLoopInRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StaticAddressLoopInResponse|null) => void
  ): UnaryResponse;
  staticOpenChannel(
    requestMessage: loop_pb.StaticOpenChannelRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StaticOpenChannelResponse|null) => void
  ): UnaryResponse;
  staticOpenChannel(
    requestMessage: loop_pb.StaticOpenChannelRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.StaticOpenChannelResponse|null) => void
  ): UnaryResponse;
  listStaticAddresses(
    requestMessage: loop_pb.ListStaticAddressesRequest,
    metadata: grpc.Metadata,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressesResponse|null) => void
  ): UnaryResponse;
  listStaticAddresses(
    requestMessage: loop_pb.ListStaticAddressesRequest,
    callback: (error: ServiceError|null, responseMessage: loop_pb.ListStaticAddressesResponse|null) => void
  ): UnaryResponse;
}


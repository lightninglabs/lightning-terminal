// package: litrpc
// file: lit-status.proto

import * as lit_status_pb from "./lit-status_pb";
import { grpc } from "@improbable-eng/grpc-web";

var Status = (function () {
  function Status() {}
  Status.serviceName = "litrpc.Status";
  return Status;
}());

Status.SubServerStatus = {
  methodName: "SubServerStatus",
  service: Status,
  requestStream: false,
  responseStream: false,
  requestType: lit_status_pb.SubServerStatusReq,
  responseType: lit_status_pb.SubServerStatusResp
};

export { Status };

function StatusClient(serviceHost, options) {
  this.serviceHost = serviceHost;
  this.options = options || {};
}

StatusClient.prototype.subServerStatus = function subServerStatus(requestMessage, metadata, callback) {
  if (arguments.length === 2) {
    callback = arguments[1];
  }
  var client = grpc.unary(Status.SubServerStatus, {
    request: requestMessage,
    host: this.serviceHost,
    metadata: metadata,
    transport: this.options.transport,
    debug: this.options.debug,
    onEnd: function (response) {
      if (callback) {
        if (response.status !== grpc.Code.OK) {
          var err = new Error(response.statusMessage);
          err.code = response.status;
          err.metadata = response.trailers;
          callback(err, null);
        } else {
          callback(null, response.message);
        }
      }
    }
  });
  return {
    cancel: function () {
      callback = null;
      client.close();
    }
  };
};

export { StatusClient };


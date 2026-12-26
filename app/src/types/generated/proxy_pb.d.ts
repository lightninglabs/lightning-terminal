// package: litrpc
// file: proxy.proto

import * as jspb from "google-protobuf";

export class BakeSuperMacaroonRequest extends jspb.Message {
  getRootKeyIdSuffix(): number;
  setRootKeyIdSuffix(value: number): void;

  getReadOnly(): boolean;
  setReadOnly(value: boolean): void;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): BakeSuperMacaroonRequest.AsObject;
  static toObject(includeInstance: boolean, msg: BakeSuperMacaroonRequest): BakeSuperMacaroonRequest.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: BakeSuperMacaroonRequest, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): BakeSuperMacaroonRequest;
  static deserializeBinaryFromReader(message: BakeSuperMacaroonRequest, reader: jspb.BinaryReader): BakeSuperMacaroonRequest;
}

export namespace BakeSuperMacaroonRequest {
  export type AsObject = {
    rootKeyIdSuffix: number,
    readOnly: boolean,
  }
}

export class BakeSuperMacaroonResponse extends jspb.Message {
  getMacaroon(): string;
  setMacaroon(value: string): void;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): BakeSuperMacaroonResponse.AsObject;
  static toObject(includeInstance: boolean, msg: BakeSuperMacaroonResponse): BakeSuperMacaroonResponse.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: BakeSuperMacaroonResponse, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): BakeSuperMacaroonResponse;
  static deserializeBinaryFromReader(message: BakeSuperMacaroonResponse, reader: jspb.BinaryReader): BakeSuperMacaroonResponse;
}

export namespace BakeSuperMacaroonResponse {
  export type AsObject = {
    macaroon: string,
  }
}

export class StopDaemonRequest extends jspb.Message {
  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): StopDaemonRequest.AsObject;
  static toObject(includeInstance: boolean, msg: StopDaemonRequest): StopDaemonRequest.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: StopDaemonRequest, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): StopDaemonRequest;
  static deserializeBinaryFromReader(message: StopDaemonRequest, reader: jspb.BinaryReader): StopDaemonRequest;
}

export namespace StopDaemonRequest {
  export type AsObject = {
  }
}

export class StopDaemonResponse extends jspb.Message {
  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): StopDaemonResponse.AsObject;
  static toObject(includeInstance: boolean, msg: StopDaemonResponse): StopDaemonResponse.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: StopDaemonResponse, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): StopDaemonResponse;
  static deserializeBinaryFromReader(message: StopDaemonResponse, reader: jspb.BinaryReader): StopDaemonResponse;
}

export namespace StopDaemonResponse {
  export type AsObject = {
  }
}

export class GetInfoRequest extends jspb.Message {
  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): GetInfoRequest.AsObject;
  static toObject(includeInstance: boolean, msg: GetInfoRequest): GetInfoRequest.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: GetInfoRequest, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): GetInfoRequest;
  static deserializeBinaryFromReader(message: GetInfoRequest, reader: jspb.BinaryReader): GetInfoRequest;
}

export namespace GetInfoRequest {
  export type AsObject = {
  }
}

export class GetInfoResponse extends jspb.Message {
  getVersion(): string;
  setVersion(value: string): void;

  getCommitHash(): string;
  setCommitHash(value: string): void;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): GetInfoResponse.AsObject;
  static toObject(includeInstance: boolean, msg: GetInfoResponse): GetInfoResponse.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: GetInfoResponse, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): GetInfoResponse;
  static deserializeBinaryFromReader(message: GetInfoResponse, reader: jspb.BinaryReader): GetInfoResponse;
}

export namespace GetInfoResponse {
  export type AsObject = {
    version: string,
    commitHash: string,
  }
}

export class ReconcileRequest extends jspb.Message {
  clearSubsystemsList(): void;
  getSubsystemsList(): Array<string>;
  setSubsystemsList(value: Array<string>): void;
  addSubsystems(value: string, index?: number): string;

  getApply(): boolean;
  setApply(value: boolean): void;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): ReconcileRequest.AsObject;
  static toObject(includeInstance: boolean, msg: ReconcileRequest): ReconcileRequest.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: ReconcileRequest, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): ReconcileRequest;
  static deserializeBinaryFromReader(message: ReconcileRequest, reader: jspb.BinaryReader): ReconcileRequest;
}

export namespace ReconcileRequest {
  export type AsObject = {
    subsystemsList: Array<string>,
    apply: boolean,
  }
}

export class ReconcileResponse extends jspb.Message {
  clearFindingsList(): void;
  getFindingsList(): Array<ReconcileFinding>;
  setFindingsList(value: Array<ReconcileFinding>): void;
  addFindings(value?: ReconcileFinding, index?: number): ReconcileFinding;

  getApplied(): boolean;
  setApplied(value: boolean): void;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): ReconcileResponse.AsObject;
  static toObject(includeInstance: boolean, msg: ReconcileResponse): ReconcileResponse.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: ReconcileResponse, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): ReconcileResponse;
  static deserializeBinaryFromReader(message: ReconcileResponse, reader: jspb.BinaryReader): ReconcileResponse;
}

export namespace ReconcileResponse {
  export type AsObject = {
    findingsList: Array<ReconcileFinding.AsObject>,
    applied: boolean,
  }
}

export class ReconcileFinding extends jspb.Message {
  getSubsystem(): string;
  setSubsystem(value: string): void;

  getKind(): string;
  setKind(value: string): void;

  getId(): string;
  setId(value: string): void;

  getDescription(): string;
  setDescription(value: string): void;

  getCount(): string;
  setCount(value: string): void;

  getRepairable(): boolean;
  setRepairable(value: boolean): void;

  getRepaired(): boolean;
  setRepaired(value: boolean): void;

  getRepairError(): string;
  setRepairError(value: string): void;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): ReconcileFinding.AsObject;
  static toObject(includeInstance: boolean, msg: ReconcileFinding): ReconcileFinding.AsObject;
  static extensions: {[key: number]: jspb.ExtensionFieldInfo<jspb.Message>};
  static extensionsBinary: {[key: number]: jspb.ExtensionFieldBinaryInfo<jspb.Message>};
  static serializeBinaryToWriter(message: ReconcileFinding, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): ReconcileFinding;
  static deserializeBinaryFromReader(message: ReconcileFinding, reader: jspb.BinaryReader): ReconcileFinding;
}

export namespace ReconcileFinding {
  export type AsObject = {
    subsystem: string,
    kind: string,
    id: string,
    description: string,
    count: string,
    repairable: boolean,
    repaired: boolean,
    repairError: string,
  }
}


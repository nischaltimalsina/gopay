package com.doqett.gopay.pos.data.remote.api

import com.doqett.gopay.pos.data.remote.dto.*
import retrofit2.Response
import retrofit2.http.*

interface GoPayApi {

    // ─── Sync ───

    @POST("api/v1/sync")
    suspend fun syncTransactions(
        @Body request: SyncRequestDto,
    ): Response<SyncResponseDto>

    // ─── Terminal ───

    @POST("api/v1/terminals")
    suspend fun registerTerminal(
        @Body request: RegisterTerminalRequestDto,
    ): Response<TerminalDto>

    @GET("api/v1/terminals/{id}")
    suspend fun getTerminal(
        @Path("id") id: Long,
    ): Response<TerminalDto>

    // ─── Blacklist ───

    @GET("api/v1/blacklist/version")
    suspend fun getBlacklistVersion(): Response<BlacklistVersionDto>

    @GET("api/v1/blacklist")
    suspend fun getBlacklist(): Response<List<BlacklistEntryDto>>

    // ─── Concessions ───

    @POST("api/v1/concessions/evaluate")
    suspend fun evaluateConcession(
        @Body request: ConcessionEvalRequestDto,
    ): Response<ConcessionEvalResultDto>

    @GET("api/v1/concessions/sync")
    suspend fun getConcessionRules(): Response<List<ConcessionRuleDto>>

    // ─── Top-up ───

    @POST("api/v1/topup")
    suspend fun topUp(
        @Body request: TopUpRequestDto,
    ): Response<TopUpResponseDto>

    // ─── Card Types ───

    @GET("api/v1/card-types")
    suspend fun getCardTypes(): Response<List<CardTypeDto>>
}

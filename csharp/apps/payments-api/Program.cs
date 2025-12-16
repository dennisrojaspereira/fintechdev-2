using FintechCsharp.Apps.PaymentsApi.Api;
using FintechCsharp.Domains.Payments;
using FintechCsharp.Domains.Payments.Application;
using FintechCsharp.Infra.Database.Payments;
using FintechCsharp.Infra.Messaging.Pix;
using Npgsql;

var builder = WebApplication.CreateBuilder(args);

var connStr = builder.Configuration.GetConnectionString("Db")
             ?? Environment.GetEnvironmentVariable("ConnectionStrings__Db")
             ?? throw new InvalidOperationException("ConnectionStrings:Db (or env ConnectionStrings__Db) is required");

builder.Services.AddSingleton(_ => NpgsqlDataSource.Create(connStr));
builder.Services.AddScoped<IPixPaymentRepository, PgPixPaymentRepository>();
builder.Services.AddSingleton<IPixGateway, BacenPixGateway>();
builder.Services.AddScoped<CreatePixPaymentUseCase>();
builder.Services.AddScoped<AuthorizePixUseCase>();
builder.Services.AddScoped<SettlePixUseCase>();

var app = builder.Build();

app.MapPaymentsEndpoints();

app.Run();

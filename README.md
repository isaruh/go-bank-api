# Endpoint

**Register**
> POST http://localhost:8080/auth/register
```
{
    "name": "example",
    "email": "example@email.com",
    "password": "example123"
}
```

<br>

**Login**
> POST http://localhost:8080/auth/login
```
{
    "email": "example@email.com",
    "password": "example123"
}
```

<br>

**Logout**
> POST http://localhost:8080/auth/logout

<br>

**Pay**
> POST http://localhost:8080/payment
```
{
    "merchant_id": "example_id",
    "amount": 100000
}
```

<br>

**My Histories**
> GET http://localhost:8080/history/my-histories
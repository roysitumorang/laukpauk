<main class="container d-flex flex-column justify-content-center align-items-center min-vh-100 py-4">
	<div class="card shadow-sm w-100 login-card">
		<div class="card-body p-4">
			<div class="text-center mb-4">
				<img src="/assets/image/logo.png" height="54" alt="LaukPauk.id">
				<h1 class="h5 mt-3 mb-0"><i class="fa-solid fa-store me-2 text-success"></i>Login Merchant</h1>
			</div>
			{{ flashSession.output() }}
			<form method="POST" action="/sessions/create{% if nextUrl %}?next={{ nextUrl }}{% endif %}">
				<input type="hidden" name="{{ tokenKey }}" value="{{ token }}">
				<div class="mb-3">
					<label class="form-label" for="mobile_phone">Nomor HP</label>
					<div class="input-group">
						<span class="input-group-text"><i class="fa-solid fa-mobile-screen fa-fw"></i></span>
						<input type="tel" id="mobile_phone" name="mobile_phone" value="{{ mobilePhone }}" class="form-control" autocomplete="username" autofocus>
					</div>
				</div>
				<div class="mb-4">
					<label class="form-label" for="password">Password</label>
					<div class="input-group">
						<span class="input-group-text"><i class="fa-solid fa-lock fa-fw"></i></span>
						<input type="password" id="password" name="password" class="form-control" autocomplete="current-password">
					</div>
				</div>
				<button type="submit" class="btn btn-success w-100"><i class="fa-solid fa-right-to-bracket me-2"></i>Masuk</button>
			</form>
		</div>
	</div>
	<p class="text-center text-body-secondary small mt-3 mb-0">&copy; LaukPauk.id. All Rights Reserved.</p>
</main>

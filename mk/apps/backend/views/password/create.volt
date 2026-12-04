<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/password/create">My Account</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">My Account</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">My Account</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="POST" action="/admin/password/create">
		<div class="mb-3">
			<label class="col-md-3 form-label" for="name">Nama</label>
			<div class="col-md-6">
				<div class="input-group">
					<span class="input-group-text">
						<span><i class="fa-solid fa-user"></i></span>
					</span>
					<input type="text" class="form-control" name="name" value="{{ currentUser.name }}" id="name" disabled>
				</div>
			</div>
		</div>
		<div class="mb-3">
			<label class="col-md-3 form-label" for="password">Password Lama</label>
			<div class="col-md-6">
				<div class="input-group">
					<span class="input-group-text">
						<span><i class="fa-solid fa-key"></i></span>
					</span>
					<input class="form-control" type="password" name="password" id="password" placeholder="Password Lama">
				</div>
			</div>
		</div>
		<div class="mb-3">
			<label class="col-md-3 form-label" for="new_password">Password Baru</label>
			<div class="col-md-6">
				<div class="input-group">
					<span class="input-group-text">
						<span><i class="fa-solid fa-key"></i></span>
					</span>
					<input class="form-control" type="password" name="new_password" id="new_password" placeholder="Password Baru">
				</div>
			</div>
		</div>
		<div class="mb-3">
			<label class="col-md-3 form-label" for="new_password_confirmation">Ulangi Password Baru</label>
			<div class="col-md-6">
				<div class="input-group">
					<span class="input-group-text">
						<span><i class="fa-solid fa-key"></i></span>
					</span>
					<input class="form-control" type="password" name="new_password_confirmation" id="new_password_confirmation" placeholder="Ulangi Password Baru">
				</div>
			</div>
		</div>
		<div class="mb-3">
			<label class="col-md-3 form-label">&nbsp;</label>
			<div class="col-md-6">
				<button class="btn btn-primary">SIMPAN</button>
			</div>
		</div>
	</form>
	</div>
</div>

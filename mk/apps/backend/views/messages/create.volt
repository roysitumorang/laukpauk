<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/messages">Kirim Pesan</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/messages">Semua Pesan</a></li>
			<li class="breadcrumb-item active" aria-current="page">Kirim Pesan</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Kirim Pesan</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="POST" action="/admin/messages/create">
		<div class="mb-3">
			<label class="form-label fw-semibold">Dari</label>
			{{ currentUser.name }}
		</div>
		<div class="mb-3">
			<label class="form-label fw-semibold">Kepada</label>
			<input class="form-control" type="text" name="recipients" value=""><br>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="email_recipient"> <span class="form-check-label">K</span></label>irim pesan ke email user<br>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="send_to_all_users"> <span class="form-check-label">K</span></label>irim pesan ini kepada semua member
		</div>
		<div class="mb-3">
			<label class="form-label fw-semibold">Subject</label>
			<input class="form-control" type="text" name="subject" value="{{ message.subject }}">
		</div>
		<div class="mb-3">
			<label class="form-label fw-semibold">Pesan</label>
			<textarea class="form-control" name="body" rows="10">{{ message.body }}</textarea>
		</div>
		<div class="mb-3">
			<button type="submit" class="btn btn-primary">KIRIM</button>
		</div>
	</form>
	</div>
</div>

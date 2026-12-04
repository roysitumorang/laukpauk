<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/messages/show/{{ message.id }}">Detail Pesan</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/messages">Inbox</a></li>
			<li class="breadcrumb-item active" aria-current="page">Detail Pesan</li>
		</ol>
	</nav>
</div>
<div class="card">
	<div class="card-header d-flex flex-wrap align-items-center justify-content-between gap-2">
		<h2 class="card-title h6 mb-0">{{ message.subject }}</h2>
		<div class="d-flex gap-2">
			<a href="/admin/messages/create" class="btn btn-sm btn-outline-secondary"><i class="fa-solid fa-pen-to-square"></i> Kirim Pesan</a>
			<form method="POST" action="/admin/messages/delete/{{ message.id }}" onsubmit="return confirm('Anda yakin menghapus pesan ini ?')">
				<button type="submit" class="btn btn-sm btn-outline-danger"><i class="fa-regular fa-trash-can"></i> Hapus</button>
			</form>
		</div>
	</div>
	<div class="card-body">
		{{ flashSession.output() }}
		<dl class="row mb-0">
			<dt class="col-sm-2">Dari</dt>
			<dd class="col-sm-10">{{ message.sender.name }}</dd>
			<dt class="col-sm-2">Tanggal</dt>
			<dd class="col-sm-10">{{ message.createdAt | datetime }}</dd>
			<dt class="col-sm-2">Subject</dt>
			<dd class="col-sm-10">{{ message.subject }}</dd>
			<dt class="col-sm-2">Pesan</dt>
			<dd class="col-sm-10">{{ message.body | nl2br }}</dd>
		</dl>
	</div>
</div>

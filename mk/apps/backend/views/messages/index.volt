<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/messages">Inbox</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Inbox</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Inbox</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<!-- Main Content //-->
	<form method="GET" action="/admin/messages/index/unread:1">
		<div class="mb-3">
			<div class="input-group"><input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Keyword"><button type="submit" class="btn btn-primary">CARI</button></div>
		</div>
	</form>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th width="5%"><b>No</b></th>
					<th><b>Dari</b></th>
					<th><b>Tanggal</b></th>
					<th><b>Subject</b></th>
					<th><b>Pesan</b></th>
					<th><b>#</b></th>
				</tr>
			</thead>
			<tbody>
			{% for message in messages %}
				<tr style="font-weight:{% if message.readAt %}normal{% else %}bold{% endif %}">
					<td>{{ message.rank }}</td>
					<td>{{ message.sender.name }}</td>
					<td>{{ message.createdAt | datetime }}</td>
					<td><a href="/admin/messages/show/{{ message.id }}">{{ message.subject }}</a></td>
					<td><a href="/admin/messages/show/{{ message.id }}">{{ message.body | slice(0, 80) }}{% if message.body | length > 80 %}....{% endif %}</a></td>
					<td><a href="javascript:void(0)" data-id="{{ message.id }}" class="delete" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a></td>
				</tr>
			{% elsefor %}
			<tr>
				<td colspan="6">Belum ada data</td>
			</tr>
			{% endfor %}
			</tbody>
		</table>
	</div>
	{% if page.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == page.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/messages/index/page:{{ i }}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	document.querySelectorAll('.delete').forEach(item => {
		item.addEventListener('click', event => {
			event.preventDefault();
			if (confirm('Anda yakin menghapus pesan ini ?')) {
				let form = document.createElement('form');
				form.method = 'POST',
				form.action = '/admin/messages/delete/' + item.dataset.id,
				document.body.appendChild(form),
				form.submit()
			}
		}, false)
	})
</script>

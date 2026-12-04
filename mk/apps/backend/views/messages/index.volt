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
		<table class="table table-striped">
			<tr>
				<td>
					<input type="text" name="keyword" value="{{ keyword }}" size="40" placeholder="Keyword">&nbsp;
					<button type="submit" class="btn btn-info">CARI</button>
				</td>
			</tr>
		</table>
	</form>
	<table class="table table-striped">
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
	{% if page.last > 1 %}
	<div class="weepaging">
		<p>
			<b>Halaman:</b>&nbsp;&nbsp;
			{% for i in pages %}
				{% if i == page.current %}
				<b>{{ i }}</b>
				{% else %}
				<a href="/admin/messages/index/page:{{ i }}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>

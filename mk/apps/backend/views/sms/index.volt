<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/sms">SMS</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/sms">SMS</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">SMS</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<a href="/admin/sms/create" title="Kirim SMS"><i class="fa-solid fa-paper-plane"></i> Kirim SMS</a><br><br>
	<table class="table table-striped">
		<thead>
			<tr>
				<th width="1%"><b>No</b></th>
				<th><b>Pesan</b></th>
				<th><b>Penerima</b></th>
				<th><b>Tanggal Pengiriman</b></th>
			</tr>
		</thead>
		<tbody>
		{% for text in texts %}
			<tr>
				<td>{{ text.rank }}</td>
				<td>{{ text.body }}</td>
				<td>{{ text.recipients }}</td>
				<td>{{ text.createdAt }}</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="4"><i>Belum ada SMS</i></td>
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
				<a href="/admin/sms/index/page:{{ i }}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>

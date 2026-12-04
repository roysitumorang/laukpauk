<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/push_notifications">Push Notifikasi</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/push_notifications">Push Notifikasi</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Push Notifikasi</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<a href="/admin/push_notifications/create" title="Kirim Notifikasi"><i class="fa-solid fa-paper-plane"></i> Kirim Notifikasi</a><br><br>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th width="1%"><b>No</b></th>
					<th><b>Keterangan</b></th>
					<th><b>Penerima</b></th>
					<th><b>Tanggal Pengiriman</b></th>
				</tr>
			</thead>
			<tbody>
			{% for notification in notifications %}
				<tr>
					<td>{{ notification.rank }}</td>
					<td>
						<p><strong>Judul :</strong><br>{% if notification.title %}{{ notification.title }}{% else %}{% endif %}</p>
						<p><strong>Pesan :</strong><br>{{ notification.message }}</p>
						<strong>Link:</strong>&nbsp;{{ notification.adminTargetUrl }}
					</td>
					<td>{{ notification.recipients }}</td>
					<td>{{ notification.createdAt }}</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="4"><i>Belum ada data</i></td>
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
			<li class="page-item"><a class="page-link" href="/admin/push_notifications{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>

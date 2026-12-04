<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/notification_templates{% if page.current > 1%}/index/page:{{ page.current }}{% endif %}">Daftar Template Notifikasi</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Template Notifikasi</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Template Notifikasi</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<p style="margin-left:5px"><i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/admin/notification_templates/create" class="new">Tambah Template Notifikasi</a></p>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th class="text-center" width="5%">No</th>
					<th class="text-center">Nama</th>
					<th class="text-center">Teks</th>
					<th class="text-center">Link Admin</th>
					<th class="text-center">Link Merchant</th>
					<th class="text-center">Link Mobile Lama</th>
					<th class="text-center">Link Mobile Baru</th>
					<th class="text-center">#</th>
				</tr>
			</thead>
			<tbody>
			{% for notificationTemplate in notificationTemplates %}
				<tr id="{{ notificationTemplate.id }}">
					<td class="text-end">{{ notificationTemplate.rank }}</td>
					<td>{{ notificationTemplate.name }}</td>
					<td>{{ notificationTemplate.title }}</td>
					<td>{{ notificationTemplate.adminTargetUrl }}</td>
					<td>{{ notificationTemplate.merchantTargetUrl }}</td>
					<td>{{ notificationTemplate.oldMobileTargetUrl }}</td>
					<td>{{ notificationTemplate.newMobileTargetUrl }}</td>
					<td class="text-center">
						<a href="/admin/notification_templates/{{ notificationTemplate.id }}/update" title="Update"><i class="fa-solid fa-pencil fa-2x"></i></a>
					</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="8"><i>Belum ada data</i></td>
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
			<li class="page-item"><a class="page-link" href="/admin/notification_templates{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>

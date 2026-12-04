<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/releases{% if page.current > 1%}/index/page:{{ page.current }}{% endif %}">Daftar Release APK</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Release APK</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Release APK</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<p style="margin-left:5px"><a type="button" href="/admin/releases/create" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah</a></p>
	<table class="table table-striped">
		<thead>
			<tr>
				<th class="text-center" width="5%">No</th>
				<th class="text-center">Versi</th>
				<th class="text-center">Tipe User</th>
				<th class="text-center">Fitur</th>
				<th class="text-center">Tanggal</th>
				<th class="text-center">#</th>
			</tr>
		</thead>
		<tbody>
		{% for release in releases %}
			<tr id="{{ release.id }}">
				<td class="text-end">{{ release.rank }}</td>
				<td>{{ release.version }}</td>
				<td>{{ release.userType }}</td>
				<td>{{ release.features }}</td>
				<td>{{ release.createdAt }}</td>
				<td class="text-center">
					<a href="/admin/releases/{{ release.id }}/update" title="Update"><i class="fa-solid fa-pencil fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="6"><i>Belum ada data</i></td>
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
				<a href="/admin/releases{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>

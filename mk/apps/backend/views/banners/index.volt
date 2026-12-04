<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/banners{% if pagination.current > 1 %}/index/page:{{ pagination.current }}{% endif %}">Banner</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Banner</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Banner</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	{{ tag.form(['action': '/admin/banners/create', 'enctype': 'multipart/form-data']) }}
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold">Gambar</label>
				{{ tag.inputFile('new_file', null, ['class': 'form-control']) }}
			</div>
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold">Status</label>
				<label class="form-check form-check-inline">{{ tag.inputRadio('published', 1, ['class': 'form-check-input', 'checked': banner.published ? true: null, 'id': 'published_' ~ 1]) }} <span class="form-check-label">T</span></label>ampilkan&nbsp;&nbsp;
				<label class="form-check form-check-inline">{{ tag.inputRadio('published', 0, ['class': 'form-check-input', 'checked': banner.published ? null: true, 'id': 'published_' ~ 0]) }} <span class="form-check-label">S</span></label>embunyikan
			</div>
			<div class="col-sm-6 col-lg">
				<button type="submit" class="btn btn-primary">UPLOAD</button>
			</div>
		</div>
	{{ tag.close('form') }}
	<div class="table-responsive">
		<table class="table table-striped align-middle">
		{% for banner in banners %}
			<tr>
				<td>
					<a href="/assets/image/{{ banner.file }}" class="image-popup-no-margins"><img src="/assets/image/{{ banner.file }}" width="300px"></a>
				</td>
				<td>
					{{ tag.form(['action': '/admin/banners/' ~ banner.id ~ '/toggle_status']) }}
						<button type="submit" class="btn btn-primary">
							<i class="fa-solid fa-eye{% if !banner.published %}-slash{% endif %} fa-2x"></i>
						</button>
					{{ tag.close('form') }}
				</td>
				<td>
					{{ tag.form(['action': '/admin/banners/' ~ banner.id ~ '/delete']) }}
						<button type="submit" class="btn btn-danger" onclick="return confirm('Anda yakin mau menghapus banner ini ?')">
							<i class="fa-regular fa-trash-can fa-2x"></i>
						</button>
					{{ tag.close('form') }}
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="3">Belum ada data</td>
			</tr>
		{% endfor %}
		</table>
	</div>
	{% if pagination.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == pagination.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/banners/index{% if userId %}/user_id:{{ userId }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>

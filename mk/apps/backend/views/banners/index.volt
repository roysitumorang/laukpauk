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
		<table class="table table-striped">
			<tr>
				<td>
					<b>Gambar :</b>
					<br>
					{{ tag.inputFile('new_file') }}
				</td>
				<td>
					<b>Status :</b>
					<br>
					{{ tag.inputRadio('published', 1, ['checked': banner.published ? true: null, 'id': 'published_' ~ 1]) }} Tampilkan&nbsp;&nbsp;
					{{ tag.inputRadio('published', 0, ['checked': banner.published ? null: true, 'id': 'published_' ~ 0]) }} Sembunyikan
				</td>
				<td>
					<button type="submit" class="btn btn-primary">UPLOAD</button>
				</td>
			</tr>
		</table>
	{{ tag.close('form') }}
	<table class="table table-striped">
	{% for banner in banners %}
		<tr>
			<td>
				<a href="/assets/image/{{ banner.file }}" class="image-popup-no-margins"><img src="/assets/image/{{ banner.file }}" border="0" width="300px"></a>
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
	{% if pagination.last > 1 %}
	<div class="weepaging">
		<p>
			<b>Halaman:</b>&nbsp;&nbsp;
			{% for i in pages %}
				{% if i == pagination.current %}
					<b>{{ i }}</b>
				{% else %}
					<a href="/admin/banners/index{% if userId %}/user_id:{{ userId }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>
